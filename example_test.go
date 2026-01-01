package storagescan_test

import (
	"errors"
	"fmt"
	"log"

	"github.com/ahollic/storagescan"
	"github.com/ethereum/go-ethereum/common"
)

// Example_basicUsage demonstrates basic usage of the storagescan package.
func Example_basicUsage() {
	// Create a contract instance
	address := common.HexToAddress("0x1f9840a85d5aF5bf1D1762F925BDADdC4201F984") // Uniswap V3 Factory
	rpcURL := "https://eth.llamarpc.com"

	contract := storagescan.New(address, rpcURL)
	defer contract.Close()

	// Load the storage layout (you need to provide the actual layout JSON from solc)
	layoutJSON := `{
		"storage": [
			{
				"label": "feeProtocol",
				"slot": "18",
				"offset": 0,
				"type": "uint16"
			}
		],
		"types": {}
	}`

	err := contract.LoadLayout(layoutJSON)
	if err != nil {
		log.Fatal(err)
	}

	// Read a variable
	value, err := contract.ReadVariable("feeProtocol")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("feeProtocol: %v\n", value)
}

// Example_mappingAccess demonstrates how to access mapping values.
func Example_mappingAccess() {
	address := common.HexToAddress("0x...")
	rpcURL := "https://eth.llamarpc.com"

	contract := storagescan.New(address, rpcURL)
	defer contract.Close()

	// Assume we have a mapping like: mapping(address => uint256) balances;
	layoutJSON := `{...}` // Your storage layout JSON
	contract.LoadLayout(layoutJSON)

	// Read the mapping variable
	balances, err := contract.ReadVariable("balances")
	if err != nil {
		log.Fatal(err)
	}

	// Type assert to MappingAccessor and access by key
	mapping, ok := balances.(storagescan.MappingAccessor)
	if !ok {
		log.Fatal("not a mapping")
	}

	// Get the key type
	keyType := mapping.KeyType()
	fmt.Printf("Mapping key type: %s\n", keyType)

	// Access a specific value by key
	userAddress := "0x1234567890123456789012345678901234567890"
	balance, err := mapping.At(userAddress)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Balance: %v\n", balance)
}

// Example_arrayAccess demonstrates how to access array elements.
func Example_arrayAccess() {
	address := common.HexToAddress("0x...")
	rpcURL := "https://eth.llamarpc.com"

	contract := storagescan.New(address, rpcURL)
	defer contract.Close()

	// Assume we have an array like: address[] owners;
	layoutJSON := `{...}` // Your storage layout JSON
	contract.LoadLayout(layoutJSON)

	// Read the array variable
	owners, err := contract.ReadVariable("owners")
	if err != nil {
		log.Fatal(err)
	}

	// Type assert to ArrayAccessor
	array, ok := owners.(storagescan.ArrayAccessor)
	if !ok {
		log.Fatal("not an array")
	}

	// Get array length
	length := array.Len()
	fmt.Printf("Array length: %d\n", length)

	// Access elements by index
	if length > 0 {
		firstOwner, err := array.At(0)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("First owner: %v\n", firstOwner)
	}
}

// Example_structAccess demonstrates how to access struct fields.
func Example_structAccess() {
	address := common.HexToAddress("0x...")
	rpcURL := "https://eth.llamarpc.com"

	contract := storagescan.New(address, rpcURL)
	defer contract.Close()

	// Assume we have a struct with multiple fields
	layoutJSON := `{...}` // Your storage layout JSON
	contract.LoadLayout(layoutJSON)

	// Read the struct variable
	tokenInfo, err := contract.ReadVariable("tokenInfo")
	if err != nil {
		log.Fatal(err)
	}

	// Type assert to StructAccessor
	structVal, ok := tokenInfo.(storagescan.StructAccessor)
	if !ok {
		log.Fatal("not a struct")
	}

	// Get all field names
	fields := structVal.Fields()
	fmt.Printf("Struct fields: %v\n", fields)

	// Access a specific field
	name, err := structVal.Field("name")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Token name: %v\n", name)

	// Access another field
	symbol, err := structVal.Field("symbol")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Token symbol: %v\n", symbol)
}

// Example_cachedContract demonstrates how to use caching for better performance.
func Example_cachedContract() {
	address := common.HexToAddress("0x...")
	rpcURL := "https://eth.llamarpc.com"

	contract := storagescan.New(address, rpcURL)
	defer contract.Close()

	layoutJSON := `{...}` // Your storage layout JSON
	contract.LoadLayout(layoutJSON)

	// Create a cached contract
	// maxCacheSize: 1000 entries
	// ttl: 1 minute
	cached := storagescan.NewCachedContract(contract, 1000, 60)

	// Read variables (will be cached)
	owner, _ := cached.ReadVariable("owner")
	totalSupply, _ := cached.ReadVariable("totalSupply")

	// Check cache stats
	hits, misses, hitRate := cached.CacheStats()
	fmt.Printf("Cache hits: %d, misses: %d, hit rate: %.2f%%\n", hits, misses, hitRate)
	fmt.Printf("Cache size: %d\n", cached.CacheSize())

	// Clear cache if needed
	cached.ClearCache()

	fmt.Printf("Owner: %v, Total Supply: %v\n", owner, totalSupply)
}

// Example_errorHandling demonstrates error handling with structured error types.
func Example_errorHandling() {
	address := common.HexToAddress("0x...")
	rpcURL := "https://eth.llamarpc.com"

	contract := storagescan.New(address, rpcURL)
	defer contract.Close()

	layoutJSON := `{...}` // Your storage layout JSON
	contract.LoadLayout(layoutJSON)

	// Try to read a non-existent variable
	_, err := contract.ReadVariable("nonExistent")
	if err != nil {
		// Check if it's a VariableError using errors.As
		var vErr *storagescan.VariableError
		if errors.As(err, &vErr) {
			fmt.Printf("Variable error: %s\n", vErr.Name)
		}

		// Check if it matches a base error using errors.Is
		if errors.Is(err, storagescan.ErrBaseVariableNotFound) {
			fmt.Println("Variable not found")
		}
	}
}

// Example_listVariables demonstrates how to list all available variables.
func Example_listVariables() {
	address := common.HexToAddress("0x...")
	rpcURL := "https://eth.llamarpc.com"

	contract := storagescan.New(address, rpcURL)
	defer contract.Close()

	layoutJSON := `{...}` // Your storage layout JSON
	contract.LoadLayout(layoutJSON)

	// List all variables
	variables := contract.ListVariables()
	for _, v := range variables {
		fmt.Printf("%s: %s\n", v.Name, v.Type)
	}
}

// Example_concurrentStructAccess demonstrates concurrent field access for structs.
func Example_concurrentStructAccess() {
	address := common.HexToAddress("0x...")
	rpcURL := "https://eth.llamarpc.com"

	contract := storagescan.New(address, rpcURL)
	defer contract.Close()

	layoutJSON := `{...}` // Your storage layout JSON
	contract.LoadLayout(layoutJSON)

	// Read a struct with many fields
	tokenInfo, _ := contract.ReadVariable("tokenInfo")
	structVal := tokenInfo.(storagescan.StructAccessor)

	// Fetch all fields concurrently with a max concurrency limit
	fields, err := structVal.FieldsConcurrent(10)
	if err != nil {
		log.Fatal(err)
	}

	for name, value := range fields {
		fmt.Printf("%s: %v\n", name, value)
	}
}
