package storagescan

import (
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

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

func (s Mapping) BitSize() uint {
	return SlotSizeBits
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
