package storagescan

import (
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"strconv"
	"strings"
)

// MappingValueI is an interface for accessing mapping values by key.
type MappingValueI interface {
	Key(k string) (interface{}, error)
	String() string
}

// MappingValue represents a decoded Solidity mapping value.
// Values can be accessed by key using the Key method.
// The storage location is calculated as keccak256(encode(key) . slot).
type MappingValue struct {
	baseSlotIndex common.Hash // Base storage slot of the mapping

	keyTyp SolidityTyp // Type of the mapping key

	valueTyp Variable // Type of the mapping value

	f GetValueStorageAtFunc // Function to read storage
}

// Key retrieves the value associated with the given key in the mapping.
// The key string is encoded based on the key type:
//   - uint/int: decimal string representation
//   - address: hex string with or without 0x prefix
//   - bytes/string: raw bytes
// Returns an error if the key type is not supported or encoding fails.
func (m MappingValue) Key(k string) (interface{}, error) {
	var keyByte []byte
	var err error
	switch m.keyTyp {
	case UintTy:
		keyByte, err = encodeUintString(k)
	case IntTy:
		keyByte, err = encodeIntString(k)
	case BytesTy:
		keyByte = encodeByteString(k)
	case StringTy:
		keyByte = []byte(k)
	case AddressTy:
		keyByte, err = encodeHexString(k)
	default:
		return nil, fmt.Errorf(ErrInvalidKeyType, m.keyTyp)

	}

	if err != nil {
		return nil, err
	}

	slotIndex := crypto.Keccak256Hash(keyByte, m.baseSlotIndex.Bytes())

	// Use WithSlot to create a copy with the new slot index (no reflection needed)
	newValueTyp := m.valueTyp.WithSlot(slotIndex)
	return newValueTyp.Value(m.f)

}

func (m MappingValue) String() string {
	return fmt.Sprintf("mapping{key:%s,value:%s}", m.keyTyp, m.valueTyp.Typ())
}

func encodeHexString(v string) ([]byte, error) {
	b := common.FromHex(v)
	if len(b) == 0 {
		return nil, fmt.Errorf("invalid hex string: %s", v)
	}
	return common.RightPadBytes(b, 32), nil
}

func encodeByteString(v string) []byte {
	if strings.Contains(v, "0x") {
		return common.RightPadBytes(common.FromHex(v), 32)
	} else {
		return common.RightPadBytes([]byte(v), 32)
	}

}

func encodeUintString(v string) ([]byte, error) {
	if strings.Contains(v, "0x") {
		return encodeHexString(v)
	} else {
		bn := new(big.Int)
		// SetString returns (*big.Int, bool) - the bool indicates success
		_, ok := bn.SetString(v, 10)
		if !ok {
			return nil, fmt.Errorf("invalid uint string: %s", v)
		}
		return common.BigToHash(bn).Bytes(), nil
	}

}

func encodeIntString(c string) ([]byte, error) {
	intVar, err := strconv.ParseInt(c, 0, 64)
	if err != nil {
		return nil, fmt.Errorf("parse int failed: %w", err)
	}
	if intVar < 0 {
		// invert and add 1
		bs := common.BigToHash(big.NewInt(intVar)).Bytes()
		ub := make([]byte, 0)
		for _, tb := range bs {
			ub = append(ub, ^tb)
		}
		rb := new(big.Int).SetBytes(ub)
		return rb.Add(rb, big.NewInt(1)).Bytes(), nil
	} else {
		return common.BigToHash(big.NewInt(intVar)).Bytes(), nil
	}

}
