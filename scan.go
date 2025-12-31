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
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"math/big"
)

// SolidityTyp represents the type of a Solidity variable.
type SolidityTyp uint8

// GetValueStorageAtFunc is a function that retrieves the value at a given storage slot.
// It returns the 32-byte value stored at the slot, or an error if the read fails.
type GetValueStorageAtFunc func(s common.Hash) ([]byte, error)

// GenGetStorageValueFunc this is a wrapper for the storage at function
//
// Deprecated: This function creates a new RPC connection that cannot be closed,
// leading to resource leaks. Use Contract.GetStorageAt instead for automatic
// connection reuse, or Contract.Close() after you're done.
//
// Example of proper usage:
//   contract := storagescan.NewContract(address, rpcNode)
//   defer contract.Close()
//   value, err := contract.GetVariableValue("variableName")
func GenGetStorageValueFunc(ctx context.Context, rpcNode string, contractAddr common.Address) GetValueStorageAtFunc {
	cli, err := ethclient.DialContext(ctx, rpcNode)
	if err != nil {
		return func(s common.Hash) ([]byte, error) {
			return nil, fmt.Errorf("dial failed: %w", err)
		}
	}
	return func(s common.Hash) ([]byte, error) {
		value, err := cli.StorageAt(ctx, contractAddr, s, nil)
		if err != nil {
			return nil, fmt.Errorf("storage at failed: %w", err)
		}
		return value, nil
	}
}

// Variable represents a Solidity variable stored in contract storage.
// It provides methods to get the type, value, length, slot, and create copies with different slots.
type Variable interface {
	// Typ returns the Solidity type of this variable.
	Typ() SolidityTyp

	// Value retrieves and decodes the value of this variable from storage.
	// The returned value is the decoded Go representation of the Solidity value.
	Value(f GetValueStorageAtFunc) (interface{}, error)

	// Len returns the bit length of this variable.
	Len() uint

	// Slot returns the storage slot index where this variable is stored.
	Slot() common.Hash

	// WithSlot returns a copy of this variable with a different slot index.
	// This is used to avoid modifying shared state when accessing nested structures.
	WithSlot(slot common.Hash) Variable

	// WithSlotAndOffset returns a copy of this variable with a different slot index and offset.
	// For types that don't support offset (like string, slice), only the slot is changed.
	// This replaces reflection-based field assignment for better type safety and performance.
	WithSlotAndOffset(slot common.Hash, offset uint) Variable
}

// Type enumerator
const (
	IntTy SolidityTyp = iota
	UintTy
	BoolTy
	StringTy
	SliceTy
	ArrayTy
	MappingTy
	AddressTy
	BytesTy
	StructTy
	FixedTy   = iota // Fixed-point numbers
	FunctionTy       // Function pointers
	TupleTy          // Tuple/multi-value
)

func (t SolidityTyp) String() string {
	switch t {
	case IntTy:
		return "int"
	case UintTy:
		return "uint"
	case BoolTy:
		return "bool"
	case StringTy:
		return "string"
	case SliceTy:
		return "slice"
	case ArrayTy:
		return "array"
	case MappingTy:
		return "mapping"
	case AddressTy:
		return "address"
	case BytesTy:
		return "bytes"
	case StructTy:
		return "struct"
	case FixedTy:
		return "fixed"
	case FunctionTy:
		return "function"
	case TupleTy:
		return "tuple"
	default:
		return "unknown"
	}
}

// SolidityInt represents a signed integer type in Solidity (int8, int16, ..., int256).
// Solidity uses two's complement for negative numbers.
type SolidityInt struct {
	SlotIndex common.Hash // Storage slot where this integer is stored

	Length uint // Bit length of the integer (8, 16, ..., 256)

	Offset uint // Bit offset within the storage slot (for packed storage)
}

func (s SolidityInt) Typ() SolidityTyp {
	return IntTy
}

func (s SolidityInt) Value(f GetValueStorageAtFunc) (interface{}, error) {
	v, err := f(s.SlotIndex)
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

func (s SolidityInt) Len() uint {
	return s.Length
}

func (s SolidityInt) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityInt) WithSlot(slot common.Hash) Variable {
	return &SolidityInt{
		SlotIndex: slot,
		Length:    s.Length,
		Offset:    s.Offset,
	}
}

func (s *SolidityInt) WithSlotAndOffset(slot common.Hash, offset uint) Variable {
	return &SolidityInt{
		SlotIndex: slot,
		Length:    s.Length,
		Offset:    offset,
	}
}

// SolidityUint represents an unsigned integer type in Solidity (uint8, uint16, ..., uint256).
type SolidityUint struct {
	SlotIndex common.Hash // Storage slot where this integer is stored

	Length uint // Bit length of the integer (8, 16, ..., 256)

	Offset uint // Bit offset within the storage slot (for packed storage)
}

func (s SolidityUint) Typ() SolidityTyp {
	return UintTy
}

func (s SolidityUint) Value(f GetValueStorageAtFunc) (interface{}, error) {
	v, err := f(s.SlotIndex)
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

func (s SolidityUint) Len() uint {
	return s.Length
}

func (s SolidityUint) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityUint) WithSlot(slot common.Hash) Variable {
	return &SolidityUint{
		SlotIndex: slot,
		Length:    s.Length,
		Offset:    s.Offset,
	}
}

func (s *SolidityUint) WithSlotAndOffset(slot common.Hash, offset uint) Variable {
	return &SolidityUint{
		SlotIndex: slot,
		Length:    s.Length,
		Offset:    offset,
	}
}

// SolidityAddress represents an Ethereum address type (20 bytes).
type SolidityAddress struct {
	SlotIndex common.Hash // Storage slot where this address is stored

	Offset uint // Bit offset within the storage slot (for packed storage)
}

func (s SolidityAddress) Typ() SolidityTyp {
	return AddressTy
}

func (s SolidityAddress) Value(f GetValueStorageAtFunc) (interface{}, error) {
	v, err := f(s.SlotIndex)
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

func (s SolidityAddress) Len() uint {
	return AddressBits
}

func (s SolidityAddress) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityAddress) WithSlot(slot common.Hash) Variable {
	return &SolidityAddress{
		SlotIndex: slot,
		Offset:    s.Offset,
	}
}

func (s *SolidityAddress) WithSlotAndOffset(slot common.Hash, offset uint) Variable {
	return &SolidityAddress{
		SlotIndex: slot,
		Offset:    offset,
	}
}

// SolidityBool represents a boolean type in Solidity.
type SolidityBool struct {
	SlotIndex common.Hash // Storage slot where this boolean is stored

	Offset uint // Bit offset within the storage slot (for packed storage)
}

func (s SolidityBool) Typ() SolidityTyp {
	return BoolTy

}

func (s SolidityBool) Value(f GetValueStorageAtFunc) (interface{}, error) {
	v, err := f(s.SlotIndex)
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

func (s SolidityBool) Len() uint {
	return BoolBits
}

func (s SolidityBool) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityBool) WithSlot(slot common.Hash) Variable {
	return &SolidityBool{
		SlotIndex: slot,
		Offset:    s.Offset,
	}
}

func (s *SolidityBool) WithSlotAndOffset(slot common.Hash, offset uint) Variable {
	return &SolidityBool{
		SlotIndex: slot,
		Offset:    offset,
	}
}

// SolidityString represents a dynamically-sized string type in Solidity.
// Short strings (≤31 bytes) are stored inline in the slot.
// Long strings (>31 bytes) are stored in separate slots with the slot calculated via keccak256.
type SolidityString struct {
	SlotIndex common.Hash // Storage slot where the string data or length is stored
}

func (s SolidityString) Typ() SolidityTyp {
	return StringTy
}

// Value calculate the string length of the current slot record
// the length of the string exceeds 31 bytes (0x1f), and the entire slot stores the length of the string*2+1
// the length of the string does not exceed 31 bytes, the rightmost bit of the entire slot stores the character length*2, and the leftmost stores the string content
// if the last digit is odd then it is a long string, otherwise it is a short  string
func (s SolidityString) Value(f GetValueStorageAtFunc) (interface{}, error) {
	data, err := f(s.SlotIndex)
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

		firstSlotIndex := crypto.Keccak256Hash(s.SlotIndex.Bytes())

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

func (s SolidityString) Len() uint {
	return SlotSizeBits
}

func (s SolidityString) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityString) WithSlot(slot common.Hash) Variable {
	return &SolidityString{
		SlotIndex: slot,
	}
}

func (s *SolidityString) WithSlotAndOffset(slot common.Hash, offset uint) Variable {
	// String type doesn't use offset, just update slot
	return s.WithSlot(slot)
}

// SolidityBytes represents a fixed-size bytes type in Solidity (bytes1, bytes2, ..., bytes32).
type SolidityBytes struct {
	SlotIndex common.Hash // Storage slot where this bytes value is stored

	Length uint // Byte length of the bytes value (1 to 32)

	Offset uint // Bit offset within the storage slot (for packed storage)
}

func (s SolidityBytes) Typ() SolidityTyp {
	return BytesTy
}

func (s SolidityBytes) Value(f GetValueStorageAtFunc) (interface{}, error) {
	v, err := f(s.SlotIndex)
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

func (s SolidityBytes) Len() uint {
	return s.Length
}

func (s SolidityBytes) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityBytes) WithSlot(slot common.Hash) Variable {
	return &SolidityBytes{
		SlotIndex: slot,
		Length:    s.Length,
		Offset:    s.Offset,
	}
}

func (s *SolidityBytes) WithSlotAndOffset(slot common.Hash, offset uint) Variable {
	return &SolidityBytes{
		SlotIndex: slot,
		Length:    s.Length,
		Offset:    offset,
	}
}

// SoliditySlice represents a dynamically-sized array type in Solidity (e.g., uint[], string[]).
// The length is stored in the slot, and elements are stored starting at keccak256(slot).
type SoliditySlice struct {
	SlotIndex common.Hash // Storage slot where the array length is stored

	UnitTyp Variable `json:"unit_typ"` // Type of the array elements
}

func (s SoliditySlice) Typ() SolidityTyp {
	return SliceTy
}

func (s SoliditySlice) Value(f GetValueStorageAtFunc) (interface{}, error) {
	lengthBytes, err := f(s.SlotIndex)
	if err != nil {
		return nil, err
	}
	length := common.BytesToHash(lengthBytes).Big().Uint64()
	valueSlotIndex := crypto.Keccak256Hash(s.SlotIndex.Bytes())

	switch s.UnitTyp.Typ() {
	case IntTy:
		si, ok := s.UnitTyp.(*SolidityInt)
		if !ok {
			return nil, fmt.Errorf("unexpected type for IntTy: %T", s.UnitTyp)
		}
		return IntSliceValue{
			slotIndex:     valueSlotIndex,
			length:        length,
			uintBitLength: si.Length,
			f:             f,
		}, nil
	case UintTy:
		su, ok := s.UnitTyp.(*SolidityUint)
		if !ok {
			return nil, fmt.Errorf("unexpected type for UintTy: %T", s.UnitTyp)
		}
		return UintSliceValue{
			slotIndex:     valueSlotIndex,
			length:        length,
			uintBitLength: su.Length,
			f:             f,
		}, nil
	case BytesTy:
		sb, ok := s.UnitTyp.(*SolidityBytes)
		if !ok {
			return nil, fmt.Errorf("unexpected type for BytesTy: %T", s.UnitTyp)
		}
		return BytesSliceValue{
			slotIndex:     valueSlotIndex,
			length:        length,
			uintBitLength: sb.Length,
			f:             f,
		}, nil
	case StructTy:
		ss, ok := s.UnitTyp.(*SolidityStruct)
		if !ok {
			return nil, fmt.Errorf("unexpected type for StructTy: %T", s.UnitTyp)
		}
		return StructSliceValue{
			slotIndex:     valueSlotIndex,
			length:        length,
			fieldValueMap: ss.FieldValueMap,
			f:             f,
		}, nil

	case BoolTy:
		return BoolSliceValue{
			slotIndex: valueSlotIndex,
			length:    length,
			f:         f,
		}, nil
	case StringTy:
		return StringSliceValue{
			slotIndex: valueSlotIndex,
			length:    length,
			f:         f,
		}, nil
	case AddressTy:
		return AddressSliceValue{
			slotIndex: valueSlotIndex,
			length:    length,
			f:         f,
		}, nil
	case SliceTy:
		ss, ok := s.UnitTyp.(*SoliditySlice)
		if !ok {
			return nil, fmt.Errorf("unexpected type for SliceTy: %T", s.UnitTyp)
		}
		return ss.Value(f)

	}
	return nil, fmt.Errorf("unsupported unit type for slice: %v", s.UnitTyp.Typ())

}

func (s SoliditySlice) Len() uint {
	return SlotSizeBits
}

func (s SolidityMapping) Len() uint {
	return SlotSizeBits
}

func (s SoliditySlice) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SoliditySlice) WithSlot(slot common.Hash) Variable {
	return &SoliditySlice{
		SlotIndex: slot,
		UnitTyp:   s.UnitTyp,
	}
}

func (s *SoliditySlice) WithSlotAndOffset(slot common.Hash, offset uint) Variable {
	// Slice type doesn't use offset, just update slot
	return s.WithSlot(slot)
}

// SolidityArray represents a fixed-size array type in Solidity (e.g., uint[10], address[5]).
// The elements are stored consecutively starting from the slot.
type SolidityArray struct {
	SlotIndex common.Hash // Storage slot where the first element is stored

	UnitLength uint64 `json:"unit_length"` // Number of elements in the array

	UnitTyp Variable `json:"unit_typ"` // Type of the array elements
}

func (s SolidityArray) Typ() SolidityTyp {
	return ArrayTy
}

func (s SolidityArray) Value(f GetValueStorageAtFunc) (interface{}, error) {
	switch s.UnitTyp.Typ() {
	case IntTy:
		si, ok := s.UnitTyp.(*SolidityInt)
		if !ok {
			return nil, fmt.Errorf("unexpected type for IntTy: %T", s.UnitTyp)
		}
		return IntSliceValue{
			slotIndex:     s.SlotIndex,
			length:        s.UnitLength,
			uintBitLength: si.Length,
			f:             f,
		}, nil
	case UintTy:
		su, ok := s.UnitTyp.(*SolidityUint)
		if !ok {
			return nil, fmt.Errorf("unexpected type for UintTy: %T", s.UnitTyp)
		}
		return UintSliceValue{
			slotIndex:     s.SlotIndex,
			length:        s.UnitLength,
			uintBitLength: su.Length,
			f:             f,
		}, nil
	case BytesTy:
		sb, ok := s.UnitTyp.(*SolidityBytes)
		if !ok {
			return nil, fmt.Errorf("unexpected type for BytesTy: %T", s.UnitTyp)
		}
		return BytesSliceValue{
			slotIndex:     s.SlotIndex,
			length:        s.UnitLength,
			uintBitLength: sb.Length,
			f:             f,
		}, nil
	case StructTy:
		ss, ok := s.UnitTyp.(*SolidityStruct)
		if !ok {
			return nil, fmt.Errorf("unexpected type for StructTy: %T", s.UnitTyp)
		}
		return StructSliceValue{
			slotIndex:     s.SlotIndex,
			length:        s.UnitLength,
			fieldValueMap: ss.FieldValueMap,
			f:             f,
		}, nil

	case BoolTy:
		return BoolSliceValue{
			length:    s.UnitLength,
			slotIndex: s.SlotIndex,
			f:         f,
		}, nil
	case StringTy:
		return StringSliceValue{
			length:    s.UnitLength,
			slotIndex: s.SlotIndex,
			f:         f,
		}, nil
	case AddressTy:
		return AddressSliceValue{
			length:    s.UnitLength,
			slotIndex: s.SlotIndex,
			f:         f,
		}, nil

	}

	return nil, fmt.Errorf("unsupported unit type for array: %v", s.UnitTyp.Typ())

}

func (s SolidityArray) Len() uint {
	return uint(s.UnitLength) * s.UnitTyp.Len()
}

func (s SolidityArray) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityArray) WithSlot(slot common.Hash) Variable {
	return &SolidityArray{
		SlotIndex:  slot,
		UnitLength: s.UnitLength,
		UnitTyp:    s.UnitTyp,
	}
}

func (s *SolidityArray) WithSlotAndOffset(slot common.Hash, offset uint) Variable {
	// Array type doesn't use offset, just update slot
	return s.WithSlot(slot)
}

// SolidityStruct represents a struct type in Solidity.
// Fields are stored consecutively in storage, potentially packed into fewer slots.
type SolidityStruct struct {
	SlotIndex common.Hash // Storage slot where the first field is stored

	// FieldValueMap maps field names to their Variable representations.
	// The Slot() of each field is the offset from the struct's base slot.
	FieldValueMap map[string]Variable
}

func (s SolidityStruct) Typ() SolidityTyp {
	return StructTy
}

func (s SolidityStruct) Value(f GetValueStorageAtFunc) (interface{}, error) {
	return StructValue{
		baseSlotIndex: s.SlotIndex,
		fieldValueMap: s.FieldValueMap,
		f:             f,
	}, nil

}

func (s SolidityStruct) Len() uint {
	var length uint
	for _, v := range s.FieldValueMap {
		length += v.Len()
	}
	return length
}

func (s SolidityStruct) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityStruct) WithSlot(slot common.Hash) Variable {
	return &SolidityStruct{
		SlotIndex:     slot,
		FieldValueMap: s.FieldValueMap,
	}
}

func (s *SolidityStruct) WithSlotAndOffset(slot common.Hash, offset uint) Variable {
	// Struct type doesn't use offset, just update slot
	return s.WithSlot(slot)
}

// SolidityMapping represents a mapping type in Solidity (e.g., mapping(address => uint)).
// Values are stored at keccak256(encode(key) . slot) where . is concatenation.
type SolidityMapping struct {
	SlotIndex common.Hash // Storage slot of the mapping

	KeyTyp SolidityTyp // Type of the mapping key

	ValueTyp Variable `json:"value_typ"` // Type of the mapping value
}

func (s SolidityMapping) Typ() SolidityTyp {
	return MappingTy
}

func (s SolidityMapping) Value(f GetValueStorageAtFunc) (interface{}, error) {
	m := MappingValue{
		baseSlotIndex: s.SlotIndex,
		keyTyp:        s.KeyTyp,
		valueTyp:      s.ValueTyp,
		f:             f,
	}
	return m, nil

}

func (s SolidityMapping) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityMapping) WithSlot(slot common.Hash) Variable {
	return &SolidityMapping{
		SlotIndex: slot,
		KeyTyp:    s.KeyTyp,
		ValueTyp:  s.ValueTyp,
	}
}

func (s *SolidityMapping) WithSlotAndOffset(slot common.Hash, offset uint) Variable {
	// Mapping type doesn't use offset, just update slot
	return s.WithSlot(slot)
}
