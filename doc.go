// Package storagescan provides utilities for reading and decoding Ethereum smart contract storage.
//
// It supports parsing Solidity storage layouts and reading values directly from the blockchain
// without calling contract methods. This is useful for inspecting contract state, debugging,
// and building blockchain analysis tools.
//
// Supported Types:
//   - Signed/Unsigned integers (int, uint)
//   - Boolean (bool)
//   - Address (address)
//   - String (string)
//   - Bytes (bytes)
//   - Arrays (fixed-size and dynamic)
//   - Mappings (mapping)
//   - Structs (struct)
//   - Fixed-point numbers (fixed)
//   - Function pointers (function)
//
// Basic Usage:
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
//	// Access mapping values
//	balances, _ := contract.ReadVariable("balances")
//	balance, _ := balances.(storagescan.MappingAccessor).Key("0x123...")
//
//	// Access array elements
//	users, _ := contract.ReadVariable("users")
//	user, _ := users.(storagescan.ArrayAccessor).At(0)
//
//	// Access struct fields
//	info, _ := contract.ReadVariable("tokenInfo")
//	name, _ := info.(storagescan.StructAccessor).Field("name")
package storagescan
