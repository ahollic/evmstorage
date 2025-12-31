package storagescan

import (
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"strings"
	"sync"
)

// StructValueI is an interface for accessing struct field values.
type StructValueI interface {
	Field(f string) (interface{}, error)
	String() string
}

// StructValue represents a decoded Solidity struct value.
// Fields can be accessed by name using the Field method.
type StructValue struct {
	baseSlotIndex common.Hash // Base storage slot of the struct

	fieldValueMap map[string]Variable // Map of field names to their Variable representations

	f GetValueStorageAtFunc // Function to read storage
}

// Field retrieves the value of a struct field by name.
// Returns an error if the field name is not found.
func (s StructValue) Field(fd string) (interface{}, error) {
	fieldValue, ok := s.fieldValueMap[fd]
	if !ok {
		return nil, fmt.Errorf(ErrFieldNotFound, fd)
	}

	// Calculate new slot index
	slotIndex := new(big.Int)
	slotIndex.Add(s.baseSlotIndex.Big(), fieldValue.Slot().Big())

	// Use WithSlot to create a copy with the new slot index (no reflection needed)
	newField := fieldValue.WithSlot(common.BigToHash(slotIndex))
	return newField.Value(s.f)

}

func (s StructValue) String() string {
	var fString string
	for fieldName := range s.fieldValueMap {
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
func (s StructValue) FieldsConcurrent(maxConcurrency int) (map[string]interface{}, error) {
	type result struct {
		name  string
		value interface{}
		err   error
	}

	resultCh := make(chan result, len(s.fieldValueMap))
	sem := make(chan struct{}, maxConcurrency)
	if maxConcurrency <= 0 {
		sem = make(chan struct{}, len(s.fieldValueMap)) // No limit
	}

	var wg sync.WaitGroup
	for fieldName := range s.fieldValueMap {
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

	results := make(map[string]interface{})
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
func (s StructValue) FieldsConcurrentWithLimit() (map[string]interface{}, error) {
	return s.FieldsConcurrent(10)
}
