package storagescan

import (
	"errors"
	"fmt"
)

// Storage layout and encoding constants
const (
	// Storage slot size in bits
	SlotSizeBits = 256

	// Storage slot size in bytes
	SlotSizeBytes = 32

	// String encoding
	LongStringFlag       = 1  // Last bit = 1 for long strings
	StringLengthMultiplier = 2 // Length is encoded as length*2
	ShortStringMaxBytes    = 31 // Max bytes for in-slot storage

	// Bit operations
	BitsPerByte = 8

	// Address size
	AddressBits = 160

	// Bool size
	BoolBits = 8

	// Default batch size for batch operations
	DefaultBatchSize = 100

	// Default cache sizes
	DefaultCacheSize = 1000
	DefaultMaxCacheSize = 10000
)

// Error message templates
const (
	ErrVariableNotFound    = "variable %q not found"
	ErrFieldNotFound        = "field %q not found"
	ErrInvalidUintString    = "invalid uint string: %s"
	ErrInvalidHexString     = "invalid hex string: %s"
	ErrIndexOutOfBounds     = "index %d out of bounds [0, %d)"
	ErrUnknownVariableType   = "unknown variable type: %s"
	ErrInvalidKeyType        = "invalid key type: %s"
	ErrParseIntFailed        = "parse int failed: %w"
	ErrSlotReadFailed        = "read slot %s for variable %s failed: %w"
	ErrDialFailed            = "dial rpc node failed: %w"
	ErrStorageLayoutParse    = "parse storage layout error: %v"
	ErrGetVariableByType     = "get variable by type %s failed: %w"
	ErrFieldReadFailed       = "failed to get value for field %s: %w"
	ErrInvalidSlot           = "invalid slot value"
)

// Base error types for use with errors.Is() and errors.As()
var (
	// ErrBaseVariableNotFound is returned when a variable name is not found in the contract
	ErrBaseVariableNotFound = errors.New("variable not found")

	// ErrBaseFieldNotFound is returned when a struct field name is not found
	ErrBaseFieldNotFound = errors.New("field not found")

	// ErrBaseIndexOutOfBounds is returned when an array index is out of range
	ErrBaseIndexOutOfBounds = errors.New("index out of bounds")

	// ErrBaseInvalidKeyType is returned when a mapping key type is not supported
	ErrBaseInvalidKeyType = errors.New("invalid key type")

	// ErrBaseUnknownType is returned when a variable type cannot be determined
	ErrBaseUnknownType = errors.New("unknown type")

	// ErrBaseDialFailed is returned when RPC connection fails
	ErrBaseDialFailed = errors.New("dial failed")

	// ErrBaseLayoutParse is returned when storage layout parsing fails
	ErrBaseLayoutParse = errors.New("layout parse failed")
)

// VariableError wraps an error with variable name context.
type VariableError struct {
	Name string
	Err  error
}

func (e *VariableError) Error() string {
	return fmt.Sprintf("variable %q: %v", e.Name, e.Err)
}

func (e *VariableError) Unwrap() error {
	return e.Err
}

// FieldError wraps an error with field name context.
type FieldError struct {
	Name string
	Err  error
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("field %q: %v", e.Name, e.Err)
}

func (e *FieldError) Unwrap() error {
	return e.Err
}

// IndexError wraps an error with index context.
type IndexError struct {
	Index uint64
	Len   uint64
	Err   error
}

func (e *IndexError) Error() string {
	return fmt.Sprintf("index %d out of bounds [0, %d)", e.Index, e.Len)
}

func (e *IndexError) Unwrap() error {
	return e.Err
}

// SlotError wraps an error with slot context.
type SlotError struct {
	Slot string
	Err  error
}

func (e *SlotError) Error() string {
	return fmt.Sprintf("slot %s: %v", e.Slot, e.Err)
}

func (e *SlotError) Unwrap() error {
	return e.Err
}
