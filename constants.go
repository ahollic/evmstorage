package storagescan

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

	// Default concurrency limit for concurrent operations
	DefaultConcurrencyLimit = 10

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
