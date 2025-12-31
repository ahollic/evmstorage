package storagescan

import (
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"strings"
)

// SolidityFixed represents a fixed-point number type in Solidity.
// Fixed-point numbers are useful for representing decimal values with precise precision.
//
// Solidity supports fixed-point types in the form fixedMxN where:
// - M is the total number of bits (8 to 256, in increments of 8)
// - N is the number of fractional bits (0 to 80, must be <= M-8)
//
// Example: fixed8x1 has 8 total bits with 1 fractional bit (range: -12.8 to 12.7)
type SolidityFixed struct {
	SlotIndex common.Hash

	// TotalBits is the total bit width (e.g., 8, 16, 32, 64, 128, 256)
	TotalBits uint

	// FractionalBits is the number of bits used for the fractional part
	FractionalBits uint

	Offset uint
}

func (s SolidityFixed) Typ() SolidityTyp {
	return FixedTy
}

// Value decodes the fixed-point number from storage
func (s SolidityFixed) Value(f GetValueStorageAtFunc) (interface{}, error) {
	data, err := f(s.SlotIndex)
	if err != nil {
		return nil, err
	}
	vb := common.BytesToHash(data).Big()
	vb.Rsh(vb, s.Offset)

	// Get mask for total bits
	mask := new(big.Int)
	mask.SetBit(mask, int(s.TotalBits), 1).Sub(mask, big.NewInt(1))
	vb.And(vb, mask)

	// Check sign bit (MSB)
	signBit := new(big.Int)
	signBit.Rsh(vb, s.TotalBits-1)

	if signBit.Uint64() == 1 {
		// Negative: convert from two's complement
		// Flip bits and add 1
		twosComp := new(big.Int)
		twosComp.Sub(mask, vb) // Invert by subtracting from mask
		twosComp.Add(twosComp, big.NewInt(1))
		vb = twosComp.Neg(twosComp)
	}

	// Convert to float by dividing by 2^FractionalBits
	divisor := new(big.Int).Exp(big.NewInt(2), big.NewInt(int64(s.FractionalBits)), nil)
	result := new(big.Float).Quo(new(big.Float).SetInt(vb), new(big.Float).SetInt(divisor))

	return result.Text('f', int(s.FractionalBits)), nil
}

func (s SolidityFixed) Len() uint {
	return s.TotalBits
}

func (s SolidityFixed) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityFixed) WithSlot(slot common.Hash) Variable {
	return &SolidityFixed{
		SlotIndex:      slot,
		TotalBits:      s.TotalBits,
		FractionalBits: s.FractionalBits,
		Offset:         s.Offset,
	}
}

func (s *SolidityFixed) WithSlotAndOffset(slot common.Hash, offset uint) Variable {
	return &SolidityFixed{
		SlotIndex:      slot,
		TotalBits:      s.TotalBits,
		FractionalBits: s.FractionalBits,
		Offset:         offset,
	}
}

// SolidityFunction represents a function type in Solidity.
// Functions are stored as a 24-byte value consisting of:
// - address (20 bytes) - the contract address
// - function selector (4 bytes) - the first 4 bytes of keccak256(function signature)
type SolidityFunction struct {
	SlotIndex common.Hash
	Offset     uint
}

// FunctionInfo contains the decoded function information
type FunctionInfo struct {
	Address   common.Address // Contract address
	Selector  []byte          // 4-byte function selector
	Signature string          // Full function signature (if available)
}

func (s SolidityFunction) Typ() SolidityTyp {
	return FunctionTy
}

// Value decodes the function from storage
func (s SolidityFunction) Value(f GetValueStorageAtFunc) (interface{}, error) {
	data, err := f(s.SlotIndex)
	if err != nil {
		return nil, err
	}

	// Function is stored as [address(20 bytes)][selector(4 bytes)] right-aligned in 32 bytes
	// Extract the last 24 bytes
	functionData := make([]byte, 24)
	copy(functionData, data[32-24:])

	// First 20 bytes are the address (left-padded)
	addressBytes := make([]byte, 20)
	copy(addressBytes, functionData[0:20])
	address := common.BytesToAddress(addressBytes)

	// Last 4 bytes are the selector
	selector := make([]byte, 4)
	copy(selector, functionData[20:24])

	return FunctionInfo{
		Address:  address,
		Selector: selector,
	}, nil
}

func (s SolidityFunction) Len() uint {
	return 192 // 24 bytes = 192 bits
}

func (s SolidityFunction) Slot() common.Hash {
	return s.SlotIndex
}

func (s *SolidityFunction) WithSlot(slot common.Hash) Variable {
	return &SolidityFunction{
		SlotIndex: slot,
		Offset:    s.Offset,
	}
}

func (s *SolidityFunction) WithSlotAndOffset(slot common.Hash, offset uint) Variable {
	return &SolidityFunction{
		SlotIndex: slot,
		Offset:    offset,
	}
}

// String returns a string representation of the function
func (fi FunctionInfo) String() string {
	return fmt.Sprintf("%s#%x", fi.Address.Hex(), fi.Selector)
}

// ParseFixedType parses a fixed type string like "fixed8x1" into total bits and fractional bits
func ParseFixedType(typeStr string) (totalBits, fractionalBits uint, err error) {
	if !strings.HasPrefix(typeStr, "fixed") && !strings.HasPrefix(typeStr, "ufixed") {
		return 0, 0, fmt.Errorf("invalid fixed type: %s", typeStr)
	}

	// Extract the MxN part
	parts := strings.Split(typeStr[6:], "x") // Remove "fixed" or "ufixed" prefix
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid fixed type format: %s", typeStr)
	}

	var m, n uint64
	_, err = fmt.Sscanf(parts[0], "%d", &m)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid total bits: %w", err)
	}
	_, err = fmt.Sscanf(parts[1], "%d", &n)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid fractional bits: %w", err)
	}

	// Validate ranges
	if m < 8 || m > 256 || m%8 != 0 {
		return 0, 0, fmt.Errorf("total bits must be 8-256 in multiples of 8, got %d", m)
	}
	if n > 80 || n > m-8 {
		return 0, 0, fmt.Errorf("fractional bits must be 0-%d and <= totalBits-8, got %d", 80, n)
	}

	return uint(m), uint(n), nil
}
