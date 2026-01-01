package storagescan

import (
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"strconv"
	"strings"
	"sync"
)

// ArrayAccessor is an interface for accessing array/slice elements by index.
type ArrayAccessor interface {
	// Len returns the number of elements in the array.
	Len() uint64

	// At retrieves the element at the given index.
	At(i uint64) (any, error)

	// String returns a string representation of the array.
	String() string
}

// UintArrayAccessor represents a dynamically-sized array of unsigned integers.
type UintArrayAccessor struct {
	slot common.Hash // Starting storage slot

	bitSize uint // Bit length of each element (8, 16, ..., 256)

	length uint64 // Number of elements in the array

	f SlotReader // Function to read storage
}

func (s UintArrayAccessor) Len() uint64 {
	return s.length
}

func (s UintArrayAccessor) At(i uint64) (any, error) {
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
	values := make([]any, 0, s.length)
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

func (s IntArrayAccessor) Len() uint64 {
	return s.length
}

func (s IntArrayAccessor) At(i uint64) (any, error) {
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
	values := make([]any, 0, s.length)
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

func (s StringArrayAccessor) Len() uint64 {
	return s.length
}

func (s StringArrayAccessor) At(i uint64) (any, error) {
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
	values := make([]any, 0, s.length)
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

func (b BoolArrayAccessor) Len() uint64 {
	return b.length
}

func (b BoolArrayAccessor) At(i uint64) (any, error) {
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
	values := make([]any, 0, b.length)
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

func (a AddressArrayAccessor) Len() uint64 {
	return a.length
}

func (a AddressArrayAccessor) At(i uint64) (any, error) {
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
	values := make([]any, 0, a.length)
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

func (b BytesArrayAccessor) Len() uint64 {
	return b.length
}

func (b BytesArrayAccessor) At(i uint64) (any, error) {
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
	values := make([]any, 0, b.length)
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

func (s StructArrayAccessor) Len() uint64 {
	return s.length
}

func (s StructArrayAccessor) At(i uint64) (any, error) {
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
	values := make([]any, 0, s.length)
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

// StructReader is an interface for accessing struct field values.
type StructReader interface {
	// Fields returns the names of all fields in the struct.
	Fields() []string

	// Field retrieves the value of a struct field by name.
	Field(f string) (any, error)

	// String returns a string representation of the struct.
	String() string
}

// StructAccessor represents a decoded Solidity struct value.
// Fields can be accessed by name using the Field method.
type StructAccessor struct {
	baseSlot common.Hash // Base storage slot of the struct

	fields map[string]Variable // Map of field names to their Variable representations

	f SlotReader // Function to read storage
}

// Fields returns the names of all fields in the struct.
func (s StructAccessor) Fields() []string {
	names := make([]string, 0, len(s.fields))
	for name := range s.fields {
		names = append(names, name)
	}
	return names
}

// Field retrieves the value of a struct field by name.
// Returns an error if the field name is not found.
func (s StructAccessor) Field(fd string) (any, error) {
	fieldValue, ok := s.fields[fd]
	if !ok {
		return nil, fmt.Errorf(ErrFieldNotFound, fd)
	}

	// Calculate new slot index
	slotIndex := new(big.Int)
	slotIndex.Add(s.baseSlot.Big(), fieldValue.Slot().Big())

	// Use WithSlot to create a copy with the new slot index (no reflection needed)
	newField := fieldValue.AtSlot(common.BigToHash(slotIndex))
	return newField.Read(s.f)

}

func (s StructAccessor) String() string {
	var fString string
	for fieldName := range s.fields {
		v, err := s.Field(fieldName)
		if err != nil {
			fString += fmt.Sprintf("%v:<error: %v> ", fieldName, err)
			continue
		}
		fString += fmt.Sprintf("%v:%v ", fieldName, v)
	}
	return "struct{" + strings.TrimRight(fString, " ") + "}"
}

// FieldsConcurrent retrieves all struct fields concurrently
// maxConcurrency limits the number of concurrent goroutines (0 for unlimited)
func (s StructAccessor) FieldsConcurrent(maxConcurrency int) (map[string]any, error) {
	type result struct {
		name  string
		value any
		err   error
	}

	resultCh := make(chan result, len(s.fields))
	sem := make(chan struct{}, maxConcurrency)
	if maxConcurrency <= 0 {
		sem = make(chan struct{}, len(s.fields)) // No limit
	}

	var wg sync.WaitGroup
	for fieldName := range s.fields {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire semaphore
			defer func() { <-sem }() // Release semaphore

			value, err := s.Field(name)
			resultCh <- result{name: name, value: value, err: err}
		}(fieldName)
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	results := make(map[string]any)
	var firstErr error
	for r := range resultCh {
		if r.err != nil && firstErr == nil {
			firstErr = r.err
		}
		results[r.name] = r.value
	}

	if firstErr != nil {
		return results, firstErr
	}
	return results, nil
}

// FieldsConcurrentWithLimit retrieves all struct fields concurrently with a default concurrency limit of 10
func (s StructAccessor) FieldsConcurrentWithLimit() (map[string]any, error) {
	return s.FieldsConcurrent(10)
}

// MappingReader is an interface for accessing mapping values by key.
type MappingReader interface {
	// KeyType returns the type of the mapping key.
	KeyType() Type

	// At retrieves the value associated with the given key.
	At(k string) (any, error)

	// String returns a string representation of the mapping.
	String() string
}

// MappingAccessor represents a decoded Solidity mapping value.
// Values can be accessed by key using the At method.
// The storage location is calculated as keccak256(encode(key) . slot).
type MappingAccessor struct {
	baseSlot common.Hash // Base storage slot of the mapping

	keyTyp Type // Type of the mapping key

	valueTyp Variable // Type of the mapping value

	f SlotReader // Function to read storage
}

// KeyType returns the type of the mapping key.
func (m MappingAccessor) KeyType() Type {
	return m.keyTyp
}

// At retrieves the value associated with the given key in the mapping.
// The key string is encoded based on the key type:
//   - uint/int: decimal string representation
//   - address: hex string with or without 0x prefix
//   - bytes/string: raw bytes
// Returns an error if the key type is not supported or encoding fails.
func (m MappingAccessor) At(k string) (any, error) {
	var keyByte []byte
	var err error
	switch m.keyTyp {
	case TypeUint:
		keyByte, err = encodeUintString(k)
	case TypeInt:
		keyByte, err = encodeIntString(k)
	case TypeBytes:
		keyByte = encodeByteString(k)
	case TypeString:
		keyByte = []byte(k)
	case TypeAddress:
		keyByte, err = encodeHexString(k)
	default:
		return nil, fmt.Errorf(ErrInvalidKeyType, m.keyTyp)

	}

	if err != nil {
		return nil, err
	}

	slotIndex := crypto.Keccak256Hash(keyByte, m.baseSlot.Bytes())

	// Use WithSlot to create a copy with the new slot index (no reflection needed)
	newValueTyp := m.valueTyp.AtSlot(slotIndex)
	return newValueTyp.Read(m.f)

}

func (m MappingAccessor) String() string {
	return fmt.Sprintf("mapping{key:%s,value:%s}", m.keyTyp, m.valueTyp.Type())
}

func encodeHexString(v string) ([]byte, error) {
	b := common.FromHex(v)
	if len(b) == 0 {
		return nil, fmt.Errorf("invalid hex string: %s", v)
	}
	return common.RightPadBytes(b, 32), nil
}

func encodeByteString(v string) []byte {
	if strings.Contains(v, "0x") {
		return common.RightPadBytes(common.FromHex(v), 32)
	} else {
		return common.RightPadBytes([]byte(v), 32)
	}

}

func encodeUintString(v string) ([]byte, error) {
	if strings.Contains(v, "0x") {
		return encodeHexString(v)
	} else {
		bn := new(big.Int)
		// SetString returns (*big.Int, bool) - the bool indicates success
		_, ok := bn.SetString(v, 10)
		if !ok {
			return nil, fmt.Errorf("invalid uint string: %s", v)
		}
		return common.BigToHash(bn).Bytes(), nil
	}

}

func encodeIntString(c string) ([]byte, error) {
	intVar, err := strconv.ParseInt(c, 0, 64)
	if err != nil {
		return nil, fmt.Errorf("parse int failed: %w", err)
	}
	if intVar < 0 {
		// invert and add 1
		bs := common.BigToHash(big.NewInt(intVar)).Bytes()
		ub := make([]byte, 0)
		for _, tb := range bs {
			ub = append(ub, ^tb)
		}
		rb := new(big.Int).SetBytes(ub)
		return rb.Add(rb, big.NewInt(1)).Bytes(), nil
	} else {
		return common.BigToHash(big.NewInt(intVar)).Bytes(), nil
	}

}
