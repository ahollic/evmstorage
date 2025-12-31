package storagescan

import (
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"strings"
)

type StructValueI interface {
	Field(f string) (interface{}, error)
	String() string
}

type StructValue struct {
	baseSlotIndex common.Hash

	filedValueMap map[string]Variable

	f GetValueStorageAtFunc
}

func (s StructValue) Field(fd string) (interface{}, error) {
	filedValue, ok := s.filedValueMap[fd]
	if !ok {
		return nil, fmt.Errorf("field %q not found", fd)
	}

	// Calculate new slot index
	slotIndex := new(big.Int)
	slotIndex.Add(s.baseSlotIndex.Big(), filedValue.Slot().Big())

	// Use WithSlot to create a copy with the new slot index (no reflection needed)
	newField := filedValue.WithSlot(common.BigToHash(slotIndex))
	return newField.Value(s.f)

}

func (s StructValue) String() string {
	var fSting string
	for filedName := range s.filedValueMap {
		v, _ := s.Field(filedName)
		fSting += fmt.Sprintf("%v:%v ", filedName, v)
	}
	return "struct{" + strings.TrimRight(fSting, " ") + "}"
}
