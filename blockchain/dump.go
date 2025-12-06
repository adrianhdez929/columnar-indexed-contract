package blockchain

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// BlockchainDump represents the serializable structure of blockchain data
type BlockchainDump struct {
	StartBlock uint64                 `json:"startBlock"`
	EndBlock   uint64                 `json:"endBlock"`
	Events     []SerializableEvent    `json:"events"`
	Transfers  []SerializableTransfer `json:"transfers"`
	Blocks     []SerializableBlock    `json:"blocks"`
}

// SerializableEvent represents an event that can be serialized
type SerializableEvent struct {
	Name      string   `json:"name"`
	EventId   string   `json:"eventId"`
	TxId      string   `json:"txId"`
	Arguments []string `json:"arguments"`
}

// SerializableTransfer represents a transfer event that can be serialized
type SerializableTransfer struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount string `json:"amount"`
	TxId   string `json:"txId"`
}

// SerializableBlock represents block data that can be serialized
type SerializableBlock struct {
	Number       uint64   `json:"number"`
	Timestamp    uint64   `json:"timestamp"`
	Hash         string   `json:"hash"`
	ParentHash   string   `json:"parentHash"`
	Transactions []string `json:"transactions"`
}

// DumpBlocks saves blockchain data to a JSON file
func DumpBlocks(startBlock uint64, endBlock uint64, events []SerializableEvent, transfers []SerializableTransfer, blocks []SerializableBlock, outputPath string) error {
	dump := BlockchainDump{
		StartBlock: startBlock,
		EndBlock:   endBlock,
		Events:     events,
		Transfers:  transfers,
		Blocks:     blocks,
	}

	// Create the directory if it doesn't exist
	err := os.MkdirAll(filepath.Dir(outputPath), 0755)
	if err != nil {
		return err
	}

	// Marshal the data to JSON
	data, err := json.MarshalIndent(dump, "", "  ")
	if err != nil {
		return err
	}

	// Write to file
	return os.WriteFile(outputPath, data, 0644)
}

// LoadBlocks loads blockchain data from a JSON file
func LoadBlocks(inputPath string) (*BlockchainDump, error) {
	// Read the file
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return nil, err
	}

	// Unmarshal the JSON data
	var dump BlockchainDump
	err = json.Unmarshal(data, &dump)
	if err != nil {
		return nil, err
	}

	return &dump, nil
}
