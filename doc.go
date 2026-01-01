// Package storagescan provides utilities for reading and decoding Ethereum smart contract storage.
//
// It supports parsing Solidity storage layouts (solc compiler output) and reading contract
// state directly from the blockchain via RPC. This is useful for inspecting contract state,
// debugging, and building blockchain analysis tools without calling contract methods.
//
// # Supported Types
//
//   - Signed/Unsigned integers (int8-int256, uint8-uint256)
//   - Boolean (bool)
//   - Address (address)
//   - String (string)
//   - Fixed-size bytes (bytes1-bytes32)
//   - Dynamic arrays (uint[], address[])
//   - Fixed-size arrays (uint[10], address[5])
//   - Mappings (mapping(address => uint))
//   - Structs (struct with multiple fields)
//   - Fixed-point numbers (fixed8x1, ufixed128x18)
//   - Function pointers (function)
//
// # Basic Usage
//
//	contract := storagescan.New(address, rpcURL)
//	defer contract.Close()
//
//	// Load the storage layout from solc output
//	err := contract.LoadLayout(layoutJSON)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Read a simple variable
//	value, err := contract.ReadVariable("owner")
//
//	// Access mapping values by key
//	balances, _ := contract.ReadVariable("balances")
//	balance, _ := balances.(storagescan.MappingAccessor).At("0x123...")
//
//	// Access array elements by index
//	users, _ := contract.ReadVariable("users")
//	user, _ := users.(storagescan.ArrayAccessor).At(0)
//	length := users.(storagescan.ArrayAccessor).Len()
//
//	// Access struct fields by name
//	info, _ := contract.ReadVariable("tokenInfo")
//	name, _ := info.(storagescan.StructAccessor).Field("name")
//	fields := info.(storagescan.StructAccessor).Fields()
//
// # Caching
//
// For better performance when reading multiple variables, use a cached contract:
//
//	cached := storagescan.NewCachedContract(contract, 1000, time.Minute)
//	value, err := cached.ReadVariable("owner")
//
// # Error Handling
//
// The package provides structured error types that support errors.Is() and errors.As():
//
//	if err != nil {
//	    var vErr *storagescan.VariableError
//	    if errors.As(err, &vErr) {
//	        // Handle variable-specific error
//	    }
//	}
package storagescan
