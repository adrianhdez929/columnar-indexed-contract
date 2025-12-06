package blockchain

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type Transaction struct {
	Hash    common.Hash
	From    string
	To      string
	Data    []byte
	Value   string
	Gas     uint64
	ChainId string
	Events  []ContractEvent
}

type Block struct {
	Number       uint64
	Transactions []Transaction
	Time         uint64
}

type ContractAbiFunction struct {
	ID     string
	Inputs []ContractAbiFunctionInput
	Name   string
	Type   string
	Args   []string
}

type ContractEvent struct {
	Name string
	Args []string
}

type ContractAbiFunctionInput struct {
	Name    string
	Type    string
	Indexed bool
}

type BlockTxData struct {
	Block  *types.Block
	Tx     *types.Transaction
	Events []ContractEvent
}

type Network string

const (
	BSC Network = "bsc"
)
