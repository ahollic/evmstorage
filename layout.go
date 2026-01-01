package storagescan

// StorageLayout represents the storage layout of a Solidity contract.
// This is typically output by the solc compiler using the --storage-layout option.
type StorageLayout struct {
	Storage []Storage              `json:"storage"` // List of storage variables
	Types   map[string]StorageType `json:"types"`   // Type definitions
}

// Storage represents a single storage variable in the contract.
type Storage struct {
	AstId    uint   `json:"astId"`    // AST node ID
	Contract string `json:"contract"` // Contract name
	Label    string `json:"label"`    // Variable name
	Offset   uint64 `json:"offset"`   // Offset within the slot in bytes
	Slot     string `json:"slot"`     // Storage slot index
	Type     string `json:"type"`     // Variable type
}

// StorageType represents a Solidity type definition.
type StorageType struct {
	Base          string    `json:"base"`           // Base type name
	Encoding      string    `json:"encoding"`       // Storage encoding (e.g., "instore", "mapping")
	Label         string    `json:"label"`          // Type label
	Members       []Storage `json:"members"`        // Struct members
	Key           string    `json:"key"`            // Mapping key type
	Value         string    `json:"value"`          // Mapping value type
	NumberOfBytes string    `json:"numberOfBytes"`  // Size in bytes for fixed-size types
}
