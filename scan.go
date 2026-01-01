// Package storagescan provides utilities for reading and decoding Ethereum smart contract storage.
//
// It supports parsing Solidity storage layouts and reading values directly from the blockchain
// without calling contract methods. This is useful for inspecting contract state, debugging,
// and building blockchain analysis tools.
//
// Supported Types:
//   - Signed/Unsigned integers (int, uint)
//   - Boolean (bool)
//   - Address (address)
//   - String (string)
//   - Bytes (bytes)
//   - Arrays (fixed-size and dynamic)
//   - Mappings (mapping)
//   - Structs (struct)
//   - Fixed-point numbers (fixed)
//   - Function pointers (function)
package storagescan

import (
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
)

// Type represents the type of a Solidity variable.
type Type uint8

// SlotReader is a function that retrieves the value at a given storage slot.
// It returns the 32-byte value stored at the slot, or an error if the read fails.
type SlotReader func(s common.Hash) ([]byte, error)

// Variable represents a Solidity variable stored in contract storage.
// It provides methods to get the type, value, length, slot, and create copies with different slots.
type Variable interface {
	// Type returns the Solidity type of this variable.
	Type() Type

	// Read retrieves and decodes the value of this variable from storage.
	// The returned value is the decoded Go representation of the Solidity value.
	Read(f SlotReader) (interface{}, error)

	// BitSize returns the bit length of this variable.
	BitSize() uint

	// Slot returns the storage slot index where this variable is stored.
	Slot() common.Hash

	// AtSlot returns a copy of this variable with a different slot index.
	// This is used to avoid modifying shared state when accessing nested structures.
	AtSlot(slot common.Hash) Variable

	// AtSlotOffset returns a copy of this variable with a different slot index and offset.
	// For types that don't support offset (like string, slice), only the slot is changed.
	// This replaces reflection-based field assignment for better type safety and performance.
	AtSlotOffset(slot common.Hash, offset uint) Variable
}

// Type enumerator
const (
	TypeInt Type = iota
	TypeUint
	TypeBool
	TypeString
	TypeDynamicArray
	TypeFixedArray
	TypeMapping
	TypeAddress
	TypeBytes
	TypeStruct
	TypeFixed   = iota // Fixed-point numbers
	TypeFunction       // Function pointers
	TypeTuple          // Tuple/multi-value
)

func (t Type) String() string {
	switch t {
	case TypeInt:
		return "int"
	case TypeUint:
		return "uint"
	case TypeBool:
		return "bool"
	case TypeString:
		return "string"
	case TypeDynamicArray:
		return "dynamic array"
	case TypeFixedArray:
		return "fixed array"
	case TypeMapping:
		return "mapping"
	case TypeAddress:
		return "address"
	case TypeBytes:
		return "bytes"
	case TypeStruct:
		return "struct"
	case TypeFixed:
		return "fixed"
	case TypeFunction:
		return "function"
	case TypeTuple:
		return "tuple"
	default:
		return "unknown"
	}
}

// Int represents a signed integer type in Solidity (int8, int16, ..., int256).
// Solidity uses two's complement for negative numbers.
type Int struct {
	slot common.Hash // Storage slot where this integer is stored

	Length uint // Bit length of the integer (8, 16, ..., 256)

	Offset uint // Bit offset within the storage slot (for packed storage)
}

func (s Int) Type() Type {
	return TypeInt
}

func (s Int) Read(f SlotReader) (interface{}, error) {
	v, err := f(s.slot)
	if err != nil {
		return nil, err
	}

	vb := common.BytesToHash(v).Big()
	vb.Rsh(vb, s.Offset)

	// get mask for length
	mask := new(big.Int)
	mask.SetBit(mask, int(s.Length), 1).Sub(mask, big.NewInt(1))

	// get value by mask
	vb.And(vb, mask)

	// signBit is 0 if the value is positive and 1 if it is negative
	signBit := new(big.Int)
	signBit.Rsh(vb, s.Length-1)
	if signBit.Uint64() == 0 {
		return vb.Uint64(), nil

	} else {
		// flip the bits
		vb.Sub(vb, big.NewInt(1))
		r := make([]byte, 0)
		for _, b := range vb.Bytes() {
			r = append(r, ^b)
		}
		// convert back to big int
		return -new(big.Int).SetBytes(r).Int64(), nil
	}

}

func (s Int) BitSize() uint {
	return s.Length
}

func (s Int) Slot() common.Hash {
	return s.slot
}

func (s *Int) AtSlot(slot common.Hash) Variable {
	return &Int{
		slot:   slot,
		Length: s.Length,
		Offset: s.Offset,
	}
}

func (s *Int) AtSlotOffset(slot common.Hash, offset uint) Variable {
	return &Int{
		slot:   slot,
		Length: s.Length,
		Offset: offset,
	}
}

// Uint represents an unsigned integer type in Solidity (uint8, uint16, ..., uint256).
type Uint struct {
	slot common.Hash // Storage slot where this integer is stored

	Length uint // Bit length of the integer (8, 16, ..., 256)

	Offset uint // Bit offset within the storage slot (for packed storage)
}

func (s Uint) Type() Type {
	return TypeUint
}

func (s Uint) Read(f SlotReader) (interface{}, error) {
	v, err := f(s.slot)
	if err != nil {
		return nil, err
	}
	vb := common.BytesToHash(v).Big()
	vb.Rsh(vb, s.Offset)

	mask := new(big.Int)
	mask.SetBit(mask, int(s.Length), 1).Sub(mask, big.NewInt(1))

	vb.And(vb, mask)

	// if vb > uint64 max, return string, else return uint64
	if vb.Cmp(big.NewInt(0).SetUint64(1<<64-1)) > 0 {
		return vb.String(), nil
	} else {
		return vb.Uint64(), nil
	}

}

func (s Uint) BitSize() uint {
	return s.Length
}

func (s Uint) Slot() common.Hash {
	return s.slot
}

func (s *Uint) AtSlot(slot common.Hash) Variable {
	return &Uint{
		slot:   slot,
		Length: s.Length,
		Offset: s.Offset,
	}
}

func (s *Uint) AtSlotOffset(slot common.Hash, offset uint) Variable {
	return &Uint{
		slot:   slot,
		Length: s.Length,
		Offset: offset,
	}
}

// Address represents an Ethereum address type (20 bytes).
type Address struct {
	slot common.Hash // Storage slot where this address is stored

	Offset uint // Bit offset within the storage slot (for packed storage)
}

func (s Address) Type() Type {
	return TypeAddress
}

func (s Address) Read(f SlotReader) (interface{}, error) {
	v, err := f(s.slot)
	if err != nil {
		return nil, err
	}
	vb := common.BytesToHash(v).Big()
	vb.Rsh(vb, s.Offset)

	lengthOffset := new(big.Int)
	lengthOffset.SetBit(lengthOffset, AddressBits, 1).Sub(lengthOffset, big.NewInt(1))

	vb.And(vb, lengthOffset)

	return common.BytesToAddress(vb.Bytes()), nil
}

func (s Address) BitSize() uint {
	return AddressBits
}

func (s Address) Slot() common.Hash {
	return s.slot
}

func (s *Address) AtSlot(slot common.Hash) Variable {
	return &Address{
		slot: slot,
		Offset:    s.Offset,
	}
}

func (s *Address) AtSlotOffset(slot common.Hash, offset uint) Variable {
	return &Address{
		slot: slot,
		Offset:    offset,
	}
}

// Bool represents a boolean type in Solidity.
type Bool struct {
	slot common.Hash // Storage slot where this boolean is stored

	Offset uint // Bit offset within the storage slot (for packed storage)
}

func (s Bool) Type() Type {
	return TypeBool
}

func (s Bool) Read(f SlotReader) (interface{}, error) {
	v, err := f(s.slot)
	if err != nil {
		return nil, err
	}
	vb := common.BytesToHash(v).Big()
	vb.Rsh(vb, s.Offset)

	lengthOffset := new(big.Int)
	lengthOffset.SetBit(lengthOffset, BoolBits, 1).Sub(lengthOffset, big.NewInt(1))

	vb.And(vb, lengthOffset)
	return vb.Uint64() == 1, nil

}

func (s Bool) BitSize() uint {
	return BoolBits
}

func (s Bool) Slot() common.Hash {
	return s.slot
}

func (s *Bool) AtSlot(slot common.Hash) Variable {
	return &Bool{
		slot: slot,
		Offset:    s.Offset,
	}
}

func (s *Bool) AtSlotOffset(slot common.Hash, offset uint) Variable {
	return &Bool{
		slot: slot,
		Offset:    offset,
	}
}

// String represents a dynamically-sized string type in Solidity.
// Short strings (≤31 bytes) are stored inline in the slot.
// Long strings (>31 bytes) are stored in separate slots with the slot calculated via keccak256.
type String struct {
	slot common.Hash // Storage slot where the string data or length is stored
}

func (s String) Type() Type {
	return TypeString
}

// Value calculate the string length of the current slot record
// the length of the string exceeds 31 bytes (0x1f), and the entire slot stores the length of the string*2+1
// the length of the string does not exceed 31 bytes, the rightmost bit of the entire slot stores the character length*2, and the leftmost stores the string content
// if the last digit is odd then it is a long string, otherwise it is a short  string
func (s String) Read(f SlotReader) (interface{}, error) {
	data, err := f(s.slot)
	if err != nil {
		return nil, err
	}
	v := common.BytesToHash(data).Big()

	// get the last digit of v
	lastDigit := v.Bit(0)

	//  equal to 1 means it is a long string
	if lastDigit == 1 {
		// get the current string length bit
		length := new(big.Int)
		length.Sub(v, big.NewInt(LongStringFlag)).Div(length, big.NewInt(StringLengthMultiplier)).Mul(length, big.NewInt(BitsPerByte))

		remainB := new(big.Int)
		remainB.Mod(length, big.NewInt(SlotSizeBits))

		slotNum := new(big.Int)
		if remainB.Uint64() == 0 {
			slotNum.Div(length, big.NewInt(SlotSizeBits))
		} else {
			slotNum.Div(length, big.NewInt(SlotSizeBits)).Add(slotNum, big.NewInt(1))
		}

		firstSlotIndex := crypto.Keccak256Hash(s.slot.Bytes())

		value, err := f(firstSlotIndex)
		if err != nil {
			return nil, err
		}

		for i := int64(1); i < slotNum.Int64()-1; i++ {
			nextSlot := new(big.Int)
			nextSlot.Add(firstSlotIndex.Big(), big.NewInt(i))
			var nextValue []byte
			nextValue, err = f(common.BigToHash(nextSlot))
			if err != nil {
				return nil, err
			}
			value = append(value, nextValue...)
		}

		lastSlotIndex := new(big.Int)
		lastSlotIndex.Add(firstSlotIndex.Big(), big.NewInt(slotNum.Int64()-1))

		lastSlotValue, err := f(common.BigToHash(lastSlotIndex))
		if err != nil {
			return nil, err
		}

		if remainB.Uint64() == 0 {
			value = append(value, lastSlotValue...)
		} else {
			// move right to get the final value
			lastValueBig := common.BytesToHash(lastSlotValue).Big()
			lastValueBig.Rsh(lastValueBig, SlotSizeBits-uint(remainB.Uint64()))
			value = append(value, lastValueBig.Bytes()...)
		}

		return string(value), nil
	} else {

		length := new(big.Int)
		length.And(v, big.NewInt(0xff))
		length.Div(length, big.NewInt(StringLengthMultiplier)).Mul(length, big.NewInt(BitsPerByte))

		v.Rsh(v, SlotSizeBits-uint(length.Uint64()))

		return string(v.Bytes()), nil
	}

}

func (s String) BitSize() uint {
	return SlotSizeBits
}

func (s String) Slot() common.Hash {
	return s.slot
}

func (s *String) AtSlot(slot common.Hash) Variable {
	return &String{
		slot: slot,
	}
}

func (s *String) AtSlotOffset(slot common.Hash, offset uint) Variable {
	// String type doesn't use offset, just update slot
	return s.AtSlot(slot)
}

// Bytes represents a fixed-size bytes type in Solidity (bytes1, bytes2, ..., bytes32).
type Bytes struct {
	slot common.Hash // Storage slot where this bytes value is stored

	Length uint // Byte length of the bytes value (1 to 32)

	Offset uint // Bit offset within the storage slot (for packed storage)
}

func (s Bytes) Type() Type {
	return TypeBytes
}

func (s Bytes) Read(f SlotReader) (interface{}, error) {
	v, err := f(s.slot)
	if err != nil {
		return nil, err
	}
	vb := common.BytesToHash(v).Big()
	vb.Rsh(vb, s.Offset)

	lengthOffset := new(big.Int)
	lengthOffset.SetBit(lengthOffset, int(s.Length), 1).Sub(lengthOffset, big.NewInt(1))

	vb.And(vb, lengthOffset)

	return string(common.TrimRightZeroes(vb.Bytes())), nil

}

func (s Bytes) BitSize() uint {
	return s.Length
}

func (s Bytes) Slot() common.Hash {
	return s.slot
}

func (s *Bytes) AtSlot(slot common.Hash) Variable {
	return &Bytes{
		slot: slot,
		Length:    s.Length,
		Offset:    s.Offset,
	}
}

func (s *Bytes) AtSlotOffset(slot common.Hash, offset uint) Variable {
	return &Bytes{
		slot: slot,
		Length:    s.Length,
		Offset:    offset,
	}
}

// Slice represents a dynamically-sized array type in Solidity (e.g., uint[], string[]).
// The length is stored in the slot, and elements are stored starting at keccak256(slot).
type Slice struct {
	slot common.Hash // Storage slot where the array length is stored

	ElemType Variable `json:"elem_type"` // Type of the array elements
}

func (s Slice) Type() Type {
	return TypeDynamicArray
}

func (s Slice) Read(f SlotReader) (interface{}, error) {
	lengthBytes, err := f(s.slot)
	if err != nil {
		return nil, err
	}
	length := common.BytesToHash(lengthBytes).Big().Uint64()
	valueSlotIndex := crypto.Keccak256Hash(s.slot.Bytes())

	switch s.ElemType.Type() {
	case TypeInt:
		si, ok := s.ElemType.(*Int)
		if !ok {
			return nil, fmt.Errorf("unexpected type for TypeInt: %T", s.ElemType)
		}
		return IntArrayAccessor{
			slot:     valueSlotIndex,
			length:   length,
			bitSize:  si.Length,
			f:        f,
		}, nil
	case TypeUint:
		su, ok := s.ElemType.(*Uint)
		if !ok {
			return nil, fmt.Errorf("unexpected type for TypeUint: %T", s.ElemType)
		}
		return UintArrayAccessor{
			slot:     valueSlotIndex,
			length:   length,
			bitSize:  su.Length,
			f:        f,
		}, nil
	case TypeBytes:
		sb, ok := s.ElemType.(*Bytes)
		if !ok {
			return nil, fmt.Errorf("unexpected type for TypeBytes: %T", s.ElemType)
		}
		return BytesArrayAccessor{
			slot:     valueSlotIndex,
			length:   length,
			bitSize:  sb.Length,
			f:        f,
		}, nil
	case TypeStruct:
		ss, ok := s.ElemType.(*Struct)
		if !ok {
			return nil, fmt.Errorf("unexpected type for TypeStruct: %T", s.ElemType)
		}
		return StructArrayAccessor{
			slot:   valueSlotIndex,
			length: length,
			fields: ss.Fields,
			f:      f,
		}, nil

	case TypeBool:
		return BoolArrayAccessor{
			slot:   valueSlotIndex,
			length: length,
			f:      f,
		}, nil
	case TypeString:
		return StringArrayAccessor{
			slot:   valueSlotIndex,
			length: length,
			f:      f,
		}, nil
	case TypeAddress:
		return AddressArrayAccessor{
			slot:   valueSlotIndex,
			length: length,
			f:      f,
		}, nil
	case TypeDynamicArray:
		ss, ok := s.ElemType.(*Slice)
		if !ok {
			return nil, fmt.Errorf("unexpected type for TypeDynamicArray: %T", s.ElemType)
		}
		return ss.Read(f)

	}
	return nil, fmt.Errorf("unsupported unit type for slice: %v", s.ElemType.Type())

}

func (s Slice) BitSize() uint {
	return SlotSizeBits
}

func (s Mapping) BitSize() uint {
	return SlotSizeBits
}

func (s Slice) Slot() common.Hash {
	return s.slot
}

func (s *Slice) AtSlot(slot common.Hash) Variable {
	return &Slice{
		slot: slot,
		ElemType:   s.ElemType,
	}
}

func (s *Slice) AtSlotOffset(slot common.Hash, offset uint) Variable {
	// Slice type doesn't use offset, just update slot
	return s.AtSlot(slot)
}

// Array represents a fixed-size array type in Solidity (e.g., uint[10], address[5]).
// The elements are stored consecutively starting from the slot.
type Array struct {
	slot common.Hash // Storage slot where the first element is stored

	Size uint64 `json:"size"` // Number of elements in the array

	ElemType Variable `json:"elem_type"` // Type of the array elements
}

func (s Array) Type() Type {
	return TypeFixedArray
}

func (s Array) Read(f SlotReader) (interface{}, error) {
	switch s.ElemType.Type() {
	case TypeInt:
		si, ok := s.ElemType.(*Int)
		if !ok {
			return nil, fmt.Errorf("unexpected type for TypeInt: %T", s.ElemType)
		}
		return IntArrayAccessor{
			slot:    s.slot,
			length:  s.Size,
			bitSize: si.Length,
			f:       f,
		}, nil
	case TypeUint:
		su, ok := s.ElemType.(*Uint)
		if !ok {
			return nil, fmt.Errorf("unexpected type for TypeUint: %T", s.ElemType)
		}
		return UintArrayAccessor{
			slot:    s.slot,
			length:  s.Size,
			bitSize: su.Length,
			f:       f,
		}, nil
	case TypeBytes:
		sb, ok := s.ElemType.(*Bytes)
		if !ok {
			return nil, fmt.Errorf("unexpected type for TypeBytes: %T", s.ElemType)
		}
		return BytesArrayAccessor{
			slot:    s.slot,
			length:  s.Size,
			bitSize: sb.Length,
			f:       f,
		}, nil
	case TypeStruct:
		ss, ok := s.ElemType.(*Struct)
		if !ok {
			return nil, fmt.Errorf("unexpected type for TypeStruct: %T", s.ElemType)
		}
		return StructArrayAccessor{
			slot:     s.slot,
			length:        s.Size,
			fields: ss.Fields,
			f:             f,
		}, nil

	case TypeBool:
		return BoolArrayAccessor{
			length:    s.Size,
			slot: s.slot,
			f:         f,
		}, nil
	case TypeString:
		return StringArrayAccessor{
			length:    s.Size,
			slot: s.slot,
			f:         f,
		}, nil
	case TypeAddress:
		return AddressArrayAccessor{
			length:    s.Size,
			slot: s.slot,
			f:         f,
		}, nil

	}

	return nil, fmt.Errorf("unsupported unit type for array: %v", s.ElemType.Type())

}

func (s Array) BitSize() uint {
	return uint(s.Size) * s.ElemType.BitSize()
}

func (s Array) Slot() common.Hash {
	return s.slot
}

func (s *Array) AtSlot(slot common.Hash) Variable {
	return &Array{
		slot:     slot,
		Size:     s.Size,
		ElemType: s.ElemType,
	}
}

func (s *Array) AtSlotOffset(slot common.Hash, offset uint) Variable {
	// Array type doesn't use offset, just update slot
	return s.AtSlot(slot)
}

// Struct represents a struct type in Solidity.
// Fields are stored consecutively in storage, potentially packed into fewer slots.
type Struct struct {
	slot common.Hash // Storage slot where the first field is stored

	// Fields maps field names to their Variable representations.
	// The Slot() of each field is the offset from the struct's base slot.
	Fields map[string]Variable
}

func (s Struct) Type() Type {
	return TypeStruct
}

func (s Struct) Read(f SlotReader) (interface{}, error) {
	return StructAccessor{
		baseSlot: s.slot,
		fields: s.Fields,
		f:             f,
	}, nil

}

func (s Struct) BitSize() uint {
	var length uint
	for _, v := range s.Fields {
		length += v.BitSize()
	}
	return length
}

func (s Struct) Slot() common.Hash {
	return s.slot
}

func (s *Struct) AtSlot(slot common.Hash) Variable {
	return &Struct{
		slot:   slot,
		Fields: s.Fields,
	}
}

func (s *Struct) AtSlotOffset(slot common.Hash, offset uint) Variable {
	// Struct type doesn't use offset, just update slot
	return s.AtSlot(slot)
}

// Mapping represents a mapping type in Solidity (e.g., mapping(address => uint)).
// Values are stored at keccak256(encode(key) . slot) where . is concatenation.
type Mapping struct {
	slot common.Hash // Storage slot of the mapping

	KeyTyp Type // Type of the mapping key

	ValueTyp Variable `json:"value_typ"` // Type of the mapping value
}

func (s Mapping) Type() Type {
	return TypeMapping
}

func (s Mapping) Read(f SlotReader) (interface{}, error) {
	m := MappingAccessor{
		baseSlot: s.slot,
		keyTyp:        s.KeyTyp,
		valueTyp:      s.ValueTyp,
		f:             f,
	}
	return m, nil

}

func (s Mapping) Slot() common.Hash {
	return s.slot
}

func (s *Mapping) AtSlot(slot common.Hash) Variable {
	return &Mapping{
		slot: slot,
		KeyTyp:    s.KeyTyp,
		ValueTyp:  s.ValueTyp,
	}
}

func (s *Mapping) AtSlotOffset(slot common.Hash, offset uint) Variable {
	// Mapping type doesn't use offset, just update slot
	return s.AtSlot(slot)
}
