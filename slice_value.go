package storagescan

import (
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
)

// SliceArrayValueI is an interface for accessing array/slice elements by index.
type SliceArrayValueI interface {
	Index(i uint64) (interface{}, error)
	String() string
}

// UintSliceValue represents a dynamically-sized array of unsigned integers.
type UintSliceValue struct {
	slotIndex common.Hash // Starting storage slot

	uintBitLength uint // Bit length of each element (8, 16, ..., 256)

	length uint64 // Number of elements in the array

	f GetValueStorageAtFunc // Function to read storage
}

func (s UintSliceValue) Index(i uint64) (interface{}, error) {
	if i >= s.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, s.length)
	}

	beginBit := i * uint64(s.uintBitLength)

	offset := beginBit % SlotSizeBits

	slotIndex := new(big.Int)
	slotIndex.Add(s.slotIndex.Big(), big.NewInt(int64(beginBit/SlotSizeBits)))

	su := SolidityUint{
		Length:    s.uintBitLength,
		Offset:    uint(offset),
		SlotIndex: common.BigToHash(slotIndex),
	}
	return su.Value(s.f)

}

func (s UintSliceValue) String() string {
	values := make([]interface{}, 0, s.length)
	for i := uint64(0); i < s.length; i++ {
		v, err := s.Index(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}

type IntSliceValue struct {
	slotIndex common.Hash

	uintBitLength uint

	length uint64

	f GetValueStorageAtFunc
}

func (s IntSliceValue) Index(i uint64) (interface{}, error) {
	if i >= s.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, s.length)
	}

	beginBit := i * uint64(s.uintBitLength)

	offset := beginBit % SlotSizeBits

	slotIndex := new(big.Int)
	slotIndex.Add(s.slotIndex.Big(), big.NewInt(int64(beginBit/SlotSizeBits)))

	si := SolidityInt{
		Length:    s.uintBitLength,
		Offset:    uint(offset),
		SlotIndex: common.BigToHash(slotIndex),
	}
	return si.Value(s.f)

}

func (s IntSliceValue) String() string {
	values := make([]interface{}, 0, s.length)
	for i := uint64(0); i < s.length; i++ {
		v, err := s.Index(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}

type StringSliceValue struct {
	slotIndex common.Hash
	length    uint64
	f         GetValueStorageAtFunc
}

func (s StringSliceValue) Index(i uint64) (interface{}, error) {
	if i >= s.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, s.length)
	}

	slotIndex := new(big.Int)
	slotIndex.Add(s.slotIndex.Big(), big.NewInt(int64(i)))
	ss := SolidityString{
		SlotIndex: common.BigToHash(slotIndex)}
	return ss.Value(s.f)

}

func (s StringSliceValue) String() string {
	values := make([]interface{}, 0, s.length)
	for i := uint64(0); i < s.length; i++ {
		v, err := s.Index(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}

type BoolSliceValue struct {
	slotIndex common.Hash
	length    uint64
	f         GetValueStorageAtFunc
}

func (b BoolSliceValue) Index(i uint64) (interface{}, error) {
	if i >= b.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, b.length)
	}

	beginBit := i * uint64(BoolBits)

	offset := beginBit % SlotSizeBits

	slotIndex := new(big.Int)
	slotIndex.Add(b.slotIndex.Big(), big.NewInt(int64(beginBit/SlotSizeBits)))

	sb := SolidityBool{
		SlotIndex: common.BigToHash(slotIndex),
		Offset:    uint(offset),
	}

	return sb.Value(b.f)

}

func (b BoolSliceValue) String() string {
	values := make([]interface{}, 0, b.length)
	for i := uint64(0); i < b.length; i++ {
		v, err := b.Index(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}

type AddressSliceValue struct {
	slotIndex common.Hash
	length    uint64
	f         GetValueStorageAtFunc
}

func (a AddressSliceValue) Index(i uint64) (interface{}, error) {
	if i >= a.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, a.length)
	}

	slotIndex := new(big.Int)
	slotIndex.Add(a.slotIndex.Big(), big.NewInt(int64(i)))
	sa := SolidityAddress{
		SlotIndex: common.BigToHash(slotIndex)}
	return sa.Value(a.f)

}

func (a AddressSliceValue) String() string {
	values := make([]interface{}, 0, a.length)
	for i := uint64(0); i < a.length; i++ {
		v, err := a.Index(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}

type BytesSliceValue struct {
	slotIndex common.Hash

	uintBitLength uint

	length uint64

	f GetValueStorageAtFunc
}

func (b BytesSliceValue) Index(i uint64) (interface{}, error) {
	if i >= b.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, b.length)
	}

	beginBit := i * uint64(b.uintBitLength)

	offset := beginBit % SlotSizeBits

	slotIndex := new(big.Int)
	slotIndex.Add(b.slotIndex.Big(), big.NewInt(int64(beginBit/SlotSizeBits)))

	sb := SolidityBytes{
		SlotIndex: common.BigToHash(slotIndex),
		Length:    b.uintBitLength,
		Offset:    uint(offset),
	}
	return sb.Value(b.f)
}

func (b BytesSliceValue) String() string {
	values := make([]interface{}, 0, b.length)
	for i := uint64(0); i < b.length; i++ {
		v, err := b.Index(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}

type StructSliceValue struct {
	slotIndex       common.Hash
	fieldValueMap   map[string]Variable
	length          uint64
	f               GetValueStorageAtFunc
	structSlotCount uint64
}

func (s *StructSliceValue) maxSlotCount() uint64 {
	if s.structSlotCount > 0 {
		return s.structSlotCount
	}
	var max uint64
	for _, fieldValue := range s.fieldValueMap {
		if fieldValue.Slot().Big().Uint64() > max {
			max = fieldValue.Slot().Big().Uint64()
		}
	}
	s.structSlotCount = max + 1
	return s.structSlotCount
}

func (s StructSliceValue) Index(i uint64) (interface{}, error) {
	if i >= s.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, s.length)
	}

	// Create a pointer receiver to call maxSlotCount
	ssv := &s
	slotIndex := new(big.Int)
	slotIndex.Add(s.slotIndex.Big(), big.NewInt(int64(i)*int64(ssv.maxSlotCount())))
	ss := SolidityStruct{
		SlotIndex:     common.BigToHash(slotIndex),
		FieldValueMap: s.fieldValueMap,
	}
	return ss.Value(s.f)
}

func (s StructSliceValue) String() string {
	values := make([]interface{}, 0, s.length)
	for i := uint64(0); i < s.length; i++ {
		v, err := s.Index(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}
