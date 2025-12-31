package storagescan

import (
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"strconv"
	"strings"
)

type MappingValueI interface {
	Key(k string) (interface{}, error)
	String() string
}

type MappingValue struct {
	baseSlotIndex common.Hash

	keyTyp SolidityTyp

	valueTyp Variable

	f GetValueStorageAtFunc
}

// slotIndex = abi.encode(key,slot)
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
		return nil, fmt.Errorf("invalid key type: %s", m.keyTyp)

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
