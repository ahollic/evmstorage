package storagescan

import (
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
)

// ArrayAccessor is an interface for accessing array/slice elements by index.
type ArrayAccessor interface {
	At(i uint64) (interface{}, error)
	String() string
}

// UintArrayAccessor represents a dynamically-sized array of unsigned integers.
type UintArrayAccessor struct {
	slot common.Hash // Starting storage slot

	bitSize uint // Bit length of each element (8, 16, ..., 256)

	length uint64 // Number of elements in the array

	f SlotReader // Function to read storage
}

func (s UintArrayAccessor) At(i uint64) (interface{}, error) {
	if i >= s.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, s.length)
	}

	beginBit := i * uint64(s.bitSize)

	offset := beginBit % SlotSizeBits

	slotIndex := new(big.Int)
	slotIndex.Add(s.slot.Big(), big.NewInt(int64(beginBit/SlotSizeBits)))

	su := Uint{
		Length:    s.bitSize,
		Offset:    uint(offset),
		slot: common.BigToHash(slotIndex),
	}
	return su.Read(s.f)

}

func (s UintArrayAccessor) String() string {
	values := make([]interface{}, 0, s.length)
	for i := uint64(0); i < s.length; i++ {
		v, err := s.At(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}

type IntArrayAccessor struct {
	slot common.Hash

	bitSize uint

	length uint64

	f SlotReader
}

func (s IntArrayAccessor) At(i uint64) (interface{}, error) {
	if i >= s.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, s.length)
	}

	beginBit := i * uint64(s.bitSize)

	offset := beginBit % SlotSizeBits

	slotIndex := new(big.Int)
	slotIndex.Add(s.slot.Big(), big.NewInt(int64(beginBit/SlotSizeBits)))

	si := Int{
		Length:    s.bitSize,
		Offset:    uint(offset),
		slot: common.BigToHash(slotIndex),
	}
	return si.Read(s.f)

}

func (s IntArrayAccessor) String() string {
	values := make([]interface{}, 0, s.length)
	for i := uint64(0); i < s.length; i++ {
		v, err := s.At(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}

type StringArrayAccessor struct {
	slot common.Hash
	length    uint64
	f         SlotReader
}

func (s StringArrayAccessor) At(i uint64) (interface{}, error) {
	if i >= s.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, s.length)
	}

	slotIndex := new(big.Int)
	slotIndex.Add(s.slot.Big(), big.NewInt(int64(i)))
	ss := String{
		slot: common.BigToHash(slotIndex)}
	return ss.Read(s.f)

}

func (s StringArrayAccessor) String() string {
	values := make([]interface{}, 0, s.length)
	for i := uint64(0); i < s.length; i++ {
		v, err := s.At(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}

type BoolArrayAccessor struct {
	slot common.Hash
	length    uint64
	f         SlotReader
}

func (b BoolArrayAccessor) At(i uint64) (interface{}, error) {
	if i >= b.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, b.length)
	}

	beginBit := i * uint64(BoolBits)

	offset := beginBit % SlotSizeBits

	slotIndex := new(big.Int)
	slotIndex.Add(b.slot.Big(), big.NewInt(int64(beginBit/SlotSizeBits)))

	sb := Bool{
		slot: common.BigToHash(slotIndex),
		Offset:    uint(offset),
	}

	return sb.Read(b.f)

}

func (b BoolArrayAccessor) String() string {
	values := make([]interface{}, 0, b.length)
	for i := uint64(0); i < b.length; i++ {
		v, err := b.At(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}

type AddressArrayAccessor struct {
	slot common.Hash
	length    uint64
	f         SlotReader
}

func (a AddressArrayAccessor) At(i uint64) (interface{}, error) {
	if i >= a.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, a.length)
	}

	slotIndex := new(big.Int)
	slotIndex.Add(a.slot.Big(), big.NewInt(int64(i)))
	sa := Address{
		slot: common.BigToHash(slotIndex)}
	return sa.Read(a.f)

}

func (a AddressArrayAccessor) String() string {
	values := make([]interface{}, 0, a.length)
	for i := uint64(0); i < a.length; i++ {
		v, err := a.At(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}

type BytesArrayAccessor struct {
	slot common.Hash

	bitSize uint

	length uint64

	f SlotReader
}

func (b BytesArrayAccessor) At(i uint64) (interface{}, error) {
	if i >= b.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, b.length)
	}

	beginBit := i * uint64(b.bitSize)

	offset := beginBit % SlotSizeBits

	slotIndex := new(big.Int)
	slotIndex.Add(b.slot.Big(), big.NewInt(int64(beginBit/SlotSizeBits)))

	sb := Bytes{
		slot: common.BigToHash(slotIndex),
		Length:    b.bitSize,
		Offset:    uint(offset),
	}
	return sb.Read(b.f)
}

func (b BytesArrayAccessor) String() string {
	values := make([]interface{}, 0, b.length)
	for i := uint64(0); i < b.length; i++ {
		v, err := b.At(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}

type StructArrayAccessor struct {
	slot       common.Hash
	fields   map[string]Variable
	length          uint64
	f               SlotReader
	structSlotCount uint64
}

func (s *StructArrayAccessor) maxSlotCount() uint64 {
	if s.structSlotCount > 0 {
		return s.structSlotCount
	}
	var max uint64
	for _, fieldValue := range s.fields {
		if fieldValue.Slot().Big().Uint64() > max {
			max = fieldValue.Slot().Big().Uint64()
		}
	}
	s.structSlotCount = max + 1
	return s.structSlotCount
}

func (s StructArrayAccessor) At(i uint64) (interface{}, error) {
	if i >= s.length {
		return nil, fmt.Errorf(ErrIndexOutOfBounds, i, s.length)
	}

	// Create a pointer receiver to call maxSlotCount
	ssv := &s
	slotIndex := new(big.Int)
	slotIndex.Add(s.slot.Big(), big.NewInt(int64(i)*int64(ssv.maxSlotCount())))
	ss := Struct{
		slot:     common.BigToHash(slotIndex),
		Fields: s.fields,
	}
	return ss.Read(s.f)
}

func (s StructArrayAccessor) String() string {
	values := make([]interface{}, 0, s.length)
	for i := uint64(0); i < s.length; i++ {
		v, err := s.At(i)
		if err != nil {
			values = append(values, fmt.Sprintf("<error: %v>", err))
			continue
		}
		values = append(values, v)
	}
	return fmt.Sprintf("%v", values)

}
