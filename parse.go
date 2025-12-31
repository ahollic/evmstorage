package storagescan

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"math/big"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type StorageLayout struct {
	Storage []Storage              `json:"storage"`
	Types   map[string]StorageType `json:"types"`
}

type Storage struct {
	AstId    uint   `json:"astId"`
	Contract string `json:"contract"`
	Label    string `json:"label"`
	Offset   uint64 `json:"offset"`
	Slot     string `json:"slot"`
	Type     string `json:"type"`
}

type StorageType struct {
	Base          string    `json:"base"`
	Encoding      string    `json:"encoding"`
	Label         string    `json:"label"`
	Members       []Storage `json:"members"`
	Key           string    `json:"key"`
	Value         string    `json:"value"`
	NumberOfBytes string    `json:"numberOfBytes"`
}

type Contract struct {
	Address common.Address `json:"address"`

	RPCNode string `json:"rpc_node"`

	// key is variable name, value is variable type
	Variables map[string]Variable `json:"variables"`

	StorageLayout StorageLayout `json:"storage_layout"`

	// client holds the ethclient for connection reuse
	client   *ethclient.Client
	clientMu sync.Mutex

	// varsMu protects concurrent access to Variables and StorageLayout
	varsMu sync.RWMutex
}

type VariableDesc struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

func NewContract(address common.Address, rpcNode string) *Contract {
	return &Contract{
		Address:   address,
		RPCNode:   rpcNode,
		Variables: map[string]Variable{},
	}
}

func (c *Contract) ParseByStorageLayout(layOutJson string) (err error) {
	c.varsMu.Lock()
	defer c.varsMu.Unlock()

	err = json.Unmarshal([]byte(layOutJson), &c.StorageLayout)
	if err != nil {
		err = fmt.Errorf("parse storage layout error: %v", err)
		return
	}
	for _, s := range c.StorageLayout.Storage {
		variableName := s.Label
		offset := s.Offset * 8
		sb := new(big.Int)
		sb.SetString(s.Slot, 10)
		slotIndex := common.BigToHash(sb)

		v, err := c.getVariableByVariableType(s.Type)
		if err != nil {
			return fmt.Errorf("get variable by type %s failed: %w", s.Type, err)
		}
		reflect.ValueOf(v).Elem().FieldByName("SlotIndex").Set(reflect.ValueOf(slotIndex))
		if v.Len() < 256 && offset != 0 {
			reflect.ValueOf(v).Elem().FieldByName("Offset").Set(reflect.ValueOf(uint(offset)))
		}
		c.Variables[variableName] = v

	}
	return
}

func (c *Contract) GetVariableValue(name string) (interface{}, error) {
	c.varsMu.RLock()
	defer c.varsMu.RUnlock()

	v, ok := c.Variables[name]
	if !ok {
		return nil, fmt.Errorf("variable %q not found", name)
	}
	return v.Value(c.GetStorageAt)
}

// initClient initializes the ethclient connection if not already initialized
func (c *Contract) initClient() error {
	c.clientMu.Lock()
	defer c.clientMu.Unlock()

	if c.client != nil {
		return nil
	}

	cli, err := ethclient.Dial(c.RPCNode)
	if err != nil {
		return fmt.Errorf("dial rpc node failed: %w", err)
	}
	c.client = cli
	return nil
}

// GetStorageAt retrieves the storage value at the given slot
func (c *Contract) GetStorageAt(s common.Hash) ([]byte, error) {
	if err := c.initClient(); err != nil {
		return nil, err
	}
	return c.client.StorageAt(context.Background(), c.Address, s, nil)
}

// Close closes the ethclient connection
func (c *Contract) Close() {
	c.clientMu.Lock()
	defer c.clientMu.Unlock()

	if c.client != nil {
		c.client.Close()
		c.client = nil
	}
}

func (c *Contract) GetAllVariables() []VariableDesc {
	c.varsMu.RLock()
	defer c.varsMu.RUnlock()

	var variables []VariableDesc
	for k, v := range c.Variables {
		variables = append(variables, VariableDesc{
			Name: k,
			Type: v.Typ().String(),
		})
	}
	// sort by name
	sort.Slice(variables, func(i, j int) bool {
		return variables[i].Name < variables[j].Name
	})
	return variables
}

func (c *Contract) getVariableByVariableType(vt string) (Variable, error) {
	if vtForm, ok := c.StorageLayout.Types[vt]; ok {
		switch vtForm.Encoding {
		case "bytes":
			// string
			return &SolidityString{}, nil
		case "inplace":
			if vtForm.Base != "" {
				// array
				arrayRegexp := regexp.MustCompile(`(.*)\[(.*)\]`)
				arrayMatch := arrayRegexp.FindStringSubmatch(vtForm.Label)
				arraySize, _ := strconv.ParseUint(arrayMatch[2], 10, 64)

				unitTyp, err := c.getVariableByVariableType(vtForm.Base)
				if err != nil {
					return nil, err
				}
				return &SolidityArray{
					UnitLength: arraySize,
					UnitTyp:    unitTyp,
				}, nil
			}
			// bytes1,uint256,int1
			regExp := regexp.MustCompile(`(bytes|uint|int)(\d+)`)
			isMatch := regExp.MatchString(vtForm.Label)
			if isMatch {
				// bytes1,uint256,int1
				subMatch := regExp.FindStringSubmatch(vtForm.Label)
				length, _ := strconv.ParseUint(subMatch[2], 10, 64)
				switch subMatch[1] {
				case "bytes":
					return &SolidityBytes{
						Length: uint(length * 8),
					}, nil
				case "uint":
					return &SolidityUint{
						Length: uint(length),
					}, nil
				case "int":
					return &SolidityInt{
						Length: uint(length),
					}, nil
				}
			} else {
				// bool,address,struct
				if vtForm.Label == "address" {
					return &SolidityAddress{}, nil
				}

				if vtForm.Label == "bool" {
					return &SolidityBool{}, nil
				}
				// enum
				if strings.HasPrefix(vtForm.Label, "enum") {
					bytesLen, _ := strconv.ParseUint(vtForm.NumberOfBytes, 10, 64)
					return &SolidityUint{
						Length: uint(bytesLen) * 8,
					}, nil
				}
				// contract
				if strings.HasPrefix(vtForm.Label, "contract") {
					return &SolidityAddress{}, nil
				}

				if strings.HasPrefix(vtForm.Label, "struct") {
					filedValueMap := make(map[string]Variable)
					for _, m := range vtForm.Members {
						offset := m.Offset * 8
						sb := new(big.Int)
						sb.SetString(m.Slot, 10)
						slotIndex := common.BigToHash(sb)

						mv, err := c.getVariableByVariableType(m.Type)
						if err != nil {
							return nil, err
						}

						reflect.ValueOf(mv).Elem().FieldByName("SlotIndex").Set(reflect.ValueOf(slotIndex))
						if mv.Len() < 256 && offset != 0 {
							reflect.ValueOf(mv).Elem().FieldByName("Offset").Set(reflect.ValueOf(uint(offset)))
						}
						filedValueMap[m.Label] = mv
					}

					return &SolidityStruct{
						FiledValueMap: filedValueMap,
					}, nil

				}

			}

		case "mapping":
			keyVar, err := c.getVariableByVariableType(vtForm.Key)
			if err != nil {
				return nil, err
			}
			valueVar, err := c.getVariableByVariableType(vtForm.Value)
			if err != nil {
				return nil, err
			}
			return &SolidityMapping{
				KeyTyp:   keyVar.Typ(),
				ValueTyp: valueVar,
			}, nil

		case "dynamic_array":
			unitTyp, err := c.getVariableByVariableType(vtForm.Base)
			if err != nil {
				return nil, err
			}
			return &SoliditySlice{
				UnitTyp: unitTyp,
			}, nil

		}

	}
	return nil, fmt.Errorf("unknown variable type: %s", vt)
}
