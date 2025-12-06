package loader

import (
	"columnar-indexed-contracts/blockchain"
)

type BlockchainLoaderFactory struct{}

func NewBlockchainLoaderFactory() BlockchainLoaderFactory {
	return BlockchainLoaderFactory{}
}

func (f BlockchainLoaderFactory) CreateLoader(network blockchain.Network, contract string) BlockchainLoader {
	switch network {
	case blockchain.BSC:
		return NewBinanceBlockchainLoader(contract)
	}

	return nil
}
