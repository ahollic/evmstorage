package storagescan

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"math/big"
	"strings"
	"sync"
)

// DefaultMaxConcurrency is the default maximum number of concurrent goroutines for batch operations.
const DefaultMaxConcurrency = 20

// MultiError aggregates multiple errors into a single error.
type MultiError []error

// Error returns a formatted string containing all errors.
func (me MultiError) Error() string {
	if len(me) == 0 {
		return "no errors"
	}
	if len(me) == 1 {
		return me[0].Error()
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%d errors occurred:", len(me)))
	for i, err := range me {
		sb.WriteString(fmt.Sprintf("\n  %d. %s", i+1, err.Error()))
	}
	return sb.String()
}

// HasErrors returns true if there are any errors.
func (me MultiError) HasErrors() bool {
	return len(me) > 0
}

// BatchGetValueFunc retrieves multiple storage values in a single batch
type BatchGetValueFunc func(slots []common.Hash) (map[common.Hash][]byte, error)

// BatchGetStorageAt retrieves multiple storage slots in a single RPC call using batch requests
func (c *Contract) BatchGetStorageAt(ctx context.Context, slots []common.Hash) (map[common.Hash][]byte, error) {
	if err := c.initClient(); err != nil {
		return nil, err
	}

	results := make(map[common.Hash][]byte)
	var mu sync.Mutex
	var wg sync.WaitGroup
	errChan := make(chan error, len(slots))

	// Semaphore to limit concurrent goroutines
	sem := make(chan struct{}, DefaultMaxConcurrency)

	// Batch size limit per RPC call
	const batchSize = 100

	for i := 0; i < len(slots); i += batchSize {
		end := i + batchSize
		if end > len(slots) {
			end = len(slots)
		}
		batch := slots[i:end]

		wg.Add(1)
		go func(batchSlots []common.Hash) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire semaphore
			defer func() { <-sem }() // Release semaphore

			for _, slot := range batchSlots {
				value, err := c.client.StorageAt(ctx, c.Address, slot, nil)
				if err != nil {
					errChan <- fmt.Errorf(ErrSlotReadFailed, slot.Hex(), "batch", err)
					return
				}
				mu.Lock()
				results[slot] = value
				mu.Unlock()
			}
		}(batch)
	}

	wg.Wait()
	close(errChan)

	// Collect all errors
	var errors MultiError
	for err := range errChan {
		errors = append(errors, err)
	}

	if errors.HasErrors() {
		return results, errors
	}

	return results, nil
}

// BatchGetStorageAtRPC retrieves multiple storage slots using ethclient batch functionality
func (c *Contract) BatchGetStorageAtRPC(ctx context.Context, slots []common.Hash) (map[common.Hash][]byte, error) {
	if err := c.initClient(); err != nil {
		return nil, err
	}

	results := make(map[common.Hash][]byte)
	var wg sync.WaitGroup
	var mu sync.Mutex
	errChan := make(chan error, len(slots))

	// Semaphore to limit concurrent goroutines
	sem := make(chan struct{}, DefaultMaxConcurrency)

	for _, slot := range slots {
		wg.Add(1)
		go func(s common.Hash) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire semaphore
			defer func() { <-sem }() // Release semaphore

			value, err := c.client.StorageAt(ctx, c.Address, s, nil)
			if err != nil {
				errChan <- fmt.Errorf(ErrSlotReadFailed, s.Hex(), "batch RPC", err)
				return
			}
			mu.Lock()
			results[s] = value
			mu.Unlock()
		}(slot)
	}

	wg.Wait()
	close(errChan)

	// Collect all errors
	var errors MultiError
	for err := range errChan {
		errors = append(errors, err)
	}

	if errors.HasErrors() {
		return results, errors
	}

	return results, nil
}

// FieldsBatch retrieves all struct fields in a single batch call
func (s StructValue) FieldsBatch(ctx context.Context, contract *Contract) (map[string]interface{}, error) {
	slots := make([]common.Hash, 0, len(s.fieldValueMap))
	slotToField := make(map[common.Hash]string)

	for name, field := range s.fieldValueMap {
		// Calculate the actual slot for this field
		slotIndex := new(big.Int)
		slotIndex.Add(s.baseSlotIndex.Big(), field.Slot().Big())
		slot := common.BigToHash(slotIndex)

		slots = append(slots, slot)
		slotToField[slot] = name
	}

	results, err := contract.BatchGetStorageAt(ctx, slots)
	if err != nil {
		return nil, err
	}

	values := make(map[string]interface{})
	for slot := range results {
		fieldName := slotToField[slot]
		fieldVar := s.fieldValueMap[fieldName]

		// Create GetValueFunc from the batch data
		f := func(s common.Hash) ([]byte, error) {
			if val, ok := results[s]; ok {
				return val, nil
			}
			// Fallback to direct RPC if not in batch results
			return contract.GetStorageAt(s)
		}

		// Use WithSlot to set the correct slot and get value
		newField := fieldVar.WithSlot(slot)
		value, err := newField.Value(f)
		if err != nil {
			return nil, fmt.Errorf("failed to get value for field %s: %w", fieldName, err)
		}
		values[fieldName] = value
	}

	return values, nil
}

// BatchClient wraps ethclient with batch request support
type BatchClient struct {
	client *ethclient.Client
	mu     sync.Mutex
}

// NewBatchClient creates a new batch client
func NewBatchClient(rpcNode string) (*BatchClient, error) {
	client, err := ethclient.Dial(rpcNode)
	if err != nil {
		return nil, err
	}
	return &BatchClient{client: client}, nil
}

// BatchGetStorageAt retrieves multiple storage slots concurrently
func (bc *BatchClient) BatchGetStorageAt(ctx context.Context, contractAddr common.Address, slots []common.Hash) (map[common.Hash][]byte, error) {
	results := make(map[common.Hash][]byte)
	var wg sync.WaitGroup
	var mu sync.Mutex
	errChan := make(chan error, len(slots))

	// Semaphore to limit concurrent goroutines
	sem := make(chan struct{}, DefaultMaxConcurrency)

	for _, slot := range slots {
		wg.Add(1)
		go func(s common.Hash) {
			defer wg.Done()
			sem <- struct{}{}        // Acquire semaphore
			defer func() { <-sem }() // Release semaphore

			value, err := bc.client.StorageAt(ctx, contractAddr, s, nil)
			if err != nil {
				errChan <- fmt.Errorf(ErrSlotReadFailed, s.Hex(), "batch client", err)
				return
			}
			mu.Lock()
			results[s] = value
			mu.Unlock()
		}(slot)
	}

	wg.Wait()
	close(errChan)

	// Collect all errors
	var errors MultiError
	for err := range errChan {
		errors = append(errors, err)
	}

	if errors.HasErrors() {
		return results, errors
	}

	return results, nil
}

// Close closes the underlying client
func (bc *BatchClient) Close() {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	if bc.client != nil {
		bc.client.Close()
	}
}
