package storagescan

import "github.com/ethereum/go-ethereum/common"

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
