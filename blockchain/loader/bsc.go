package loader

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"

	"columnar-indexed-contracts/blockchain"
	"columnar-indexed-contracts/database"
)

type BlockchainLoader interface {
	LoadBlocks(contractAddress string, dbMan database.DbManager, startBlock uint64, blockCount int) ([]blockchain.Block, error)
	DumpBlocksToFile([]blockchain.Block) error
	LoadBlocksFromFile() ([]blockchain.Block, error)
	AbiManager() blockchain.AbiManager
	Client() *ethclient.Client
}

type BinanceBlockchainLoader struct {
	abiMan    blockchain.AbiManager
	rpcClient *ethclient.Client
}

func NewBinanceBlockchainLoader(contract string) BlockchainLoader {
	rpcUrl := "https://bsc-dataseed1.binance.org/"
	manager, _ := blockchain.NewAbiManager(contract)
	client, _ := ethclient.Dial(rpcUrl)

	return &BinanceBlockchainLoader{
		rpcClient: client,
		abiMan:    manager,
	}
}

func (l *BinanceBlockchainLoader) AbiManager() blockchain.AbiManager {
	return l.abiMan
}

func (l *BinanceBlockchainLoader) Client() *ethclient.Client {
	return l.rpcClient
}

func (l *BinanceBlockchainLoader) DumpBlocksToFile(blocks []blockchain.Block) error {
	filename := "blocks.json"

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("error creating file: %v", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(blocks); err != nil {
		return fmt.Errorf("error encoding blocks: %v", err)
	}

	return nil
}

func (l *BinanceBlockchainLoader) LoadBlocksFromFile() ([]blockchain.Block, error) {
	filename := "blocks.json"
	file, err := os.Open(filename)

	if err != nil {
		return nil, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	var currentBlocks []blockchain.Block
	decoder := json.NewDecoder(file)

	if err := decoder.Decode(&currentBlocks); err != nil {
		return nil, fmt.Errorf("error decoding file content: %v", err)
	}

	return currentBlocks, nil
}

func (l *BinanceBlockchainLoader) LoadBlocks(contractAddress string, dbMan database.DbManager, startBlock uint64, blockCount int) ([]blockchain.Block, error) {
	// manager, err := blockchain.NewAbiManager(contractAddress)

	// if err != nil {
	// 	return nil, fmt.Errorf("error while loading abi manager: %v", err)

	// }

	// latestBlock, err := client.BlockNumber(ctx)
	// if err != nil {
	// 	return nil, fmt.Errorf("failed to get latest block number: %v", err)
	// }

	fmt.Printf("Starting reverse sync from block: %d\n", startBlock)

	blocks := make([]blockchain.Block, 0)

	i := int64(startBlock) - 1
	maxBlock := i + int64(blockCount)

	for i < maxBlock {
		i++

		blck, err := l.rpcClient.BlockByNumber(context.Background(), big.NewInt(i))
		log.Printf("Fetching block %d", i)
		if err != nil {
			return nil, fmt.Errorf("error fetching block %d: %v", i, err)
		}

		block := blockchain.Block{
			Number:       blck.NumberU64(),
			Transactions: make([]blockchain.Transaction, 0),
			Time:         blck.Time(),
		}

		txs := blck.Transactions()
		log.Printf("Found %d transactions", len(txs))

		for _, tx := range txs {
			fmt.Printf("found tx in block %d\n", blck.NumberU64())
			msg, err := types.Sender(types.NewLondonSigner(tx.ChainId()), tx)
			if err != nil {
				fmt.Println("error getting tx sender")
				continue
			}

			var to string

			if tx.To() == nil {
				receipt, err := l.rpcClient.TransactionReceipt(context.Background(), tx.Hash())
				if err != nil {
					return nil, fmt.Errorf("error fetching receipt for transaction %s: %v", tx.Hash().Hex(), err)
				}
				if receipt.ContractAddress.Hex() != contractAddress {
					log.Printf("Skipping contract creation transaction %s, not related to %s", tx.Hash().Hex(), contractAddress)
					continue
				}

				log.Printf("Contract creation transaction %s found, contract address: %s", tx.Hash().Hex(), receipt.ContractAddress.Hex())
				to = receipt.ContractAddress.Hex()
			}

			if tx.To() != nil && tx.To().String() != contractAddress && msg.Hex() != contractAddress {
				// Just add contract related txs
				fmt.Println("skipping non related tx")
				continue
			}

			data := tx.Data()

			if len(data) == 0 {
				// Non contract call tx
				continue
			}

			if to == "" {
				to = tx.To().Hex()
			}

			receipt, err := l.rpcClient.TransactionReceipt(context.Background(), tx.Hash())
			if err != nil {
				continue
			}

			var events []blockchain.ContractEvent
			for _, logEntry := range receipt.Logs {
				for _, event := range l.abiMan.ABI.Events {
					if len(logEntry.Topics) == 0 {
						continue
					}
					// Compare the event signature hash
					if logEntry.Topics[0].Hex() == l.abiMan.GetEventHash(event.Name) {
						// Unpack event data
						eventData, err := l.abiMan.ABI.UnpackIntoMap(event.Name, logEntry.Data)
						if err != nil {
							log.Printf("Failed to unpack event %s: %v", event.Name, err)
							continue
						}
						// Add indexed arguments from topics
						indexedArgs := []string{}
						for i := 1; i < len(logEntry.Topics); i++ {
							indexedArgs = append(indexedArgs, logEntry.Topics[i].Hex())
						}
						// Add non-indexed arguments from unpacked data
						nonIndexedArgs := []string{}
						// Filter non-indexed inputs manually
						var nonIndexedInputs []blockchain.ContractAbiFunctionInput
						for _, input := range event.Inputs {
							if !input.Indexed {
								nonIndexedInputs = append(nonIndexedInputs, input)
							}
						}
						for _, input := range nonIndexedInputs {
							if value, exists := eventData[input.Name]; exists {
								nonIndexedArgs = append(nonIndexedArgs, fmt.Sprintf("%v", value))
							}
						}
						args := append(indexedArgs, nonIndexedArgs...)
						events = append(events, blockchain.ContractEvent{Name: event.Name, Args: args})
						break
					}
				}
			}

			txData := blockchain.Transaction{
				Hash:    tx.Hash(),
				From:    msg.Hex(),
				To:      to,
				Data:    tx.Data(),
				Value:   tx.Value().String(),
				Gas:     tx.Gas(),
				ChainId: tx.ChainId().String(),
				Events:  events,
			}

			block.Transactions = append(block.Transactions, txData)
		}

		if len(block.Transactions) > 0 {
			blocks = append(blocks, block)
		}
	}

	return blocks, nil

	// OLD LOGIC
	// 	// for _, tx := range txs {
	// 	// 	log.Printf("Transaction hash: %s", tx.Hash().Hex())
	// 	// 	log.Printf("Transaction type: %d", tx.Type())
	// 	// 	log.Printf("Transaction to: %s", tx.To())

	// 	// }

	// 	for _, tx := range txs {
	// 		msg, err := types.Sender(types.NewLondonSigner(tx.ChainId()), tx)
	// 		if err != nil {
	// 			continue
	// 		}

	// 		var to string

	// 		if tx.To() == nil {
	// 			receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
	// 			if err != nil {
	// 				return nil, fmt.Errorf("Error fetching receipt for transaction %s: %v", tx.Hash().Hex(), err)
	// 			}
	// 			if receipt.ContractAddress.Hex() != contractAddress {
	// 				log.Printf("Skipping contract creation transaction %s, not related to %s", tx.Hash().Hex(), contractAddress)
	// 				continue
	// 			}

	// 			log.Printf("Contract creation transaction %s found, contract address: %s", tx.Hash().Hex(), receipt.ContractAddress.Hex())
	// 			to = receipt.ContractAddress.Hex()
	// 		}

	// 		if tx.To() != nil && tx.To().String() != contractAddress && msg.Hex() != contractAddress {
	// 			// Just add contract related txs
	// 			continue
	// 		}

	// 		data := tx.Data()

	// 		if len(data) == 0 {
	// 			// Non contract call tx
	// 			continue
	// 		}

	// receipt, err := client.TransactionReceipt(context.Background(), tx.Hash())
	// 		if err != nil {
	// 			continue
	// 		}
	// 		var events []blockchain.ContractEvent
	// 		for _, logEntry := range receipt.Logs {
	// 			for _, event := range manager.ABI.Events {
	// 				if len(logEntry.Topics) == 0 {
	// 					continue
	// 				}
	// 				// Compare the event signature hash
	// 				if logEntry.Topics[0].Hex() == manager.GetEventHash(event.Name) {
	// 					// Unpack event data
	// 					eventData, err := manager.ABI.UnpackIntoMap(event.Name, logEntry.Data)
	// 					if err != nil {
	// 						log.Printf("Failed to unpack event %s: %v", event.Name, err)
	// 						continue
	// 					}
	// 					// Add indexed arguments from topics
	// 					indexedArgs := []string{}
	// 					for i := 1; i < len(logEntry.Topics); i++ {
	// 						indexedArgs = append(indexedArgs, logEntry.Topics[i].Hex())
	// 					}
	// 					// Add non-indexed arguments from unpacked data
	// 					nonIndexedArgs := []string{}
	// 					// Filter non-indexed inputs manually
	// 					var nonIndexedInputs []blockchain.ContractAbiFunctionInput
	// 					for _, input := range event.Inputs {
	// 						if !input.Indexed {
	// 							nonIndexedInputs = append(nonIndexedInputs, input)
	// 						}
	// 					}
	// 					for _, input := range nonIndexedInputs {
	// 						if value, exists := eventData[input.Name]; exists {
	// 							nonIndexedArgs = append(nonIndexedArgs, fmt.Sprintf("%v", value))
	// 						}
	// 					}
	// 					args := append(indexedArgs, nonIndexedArgs...)
	// 					events = append(events, blockchain.ContractEvent{Name: event.Name, Args: args})
	// 					break
	// 				}
	// 			}
	// 		}

	// 		txData := blockchain.BlockTxData{
	// 			Block:  block,
	// 			Tx:     tx,
	// 			Events: events,
	// 		}

	// 		if to == "" {
	// 			to = tx.To().Hex()
	// 		}

	// 		log.Printf("Found tx data: %v", txData)

	// 		err = l.dbMan.InsertTx(block, txData.Tx, txData.Events, to)
	// 		if err != nil {
	// 			log.Printf("Error inserting transaction into database: %v", err)
	// 			continue
	// 		}
	// 	}

	// 	err = l.dbMan.InsertBlock(block)

	// 	if err != nil {
	// 		log.Printf("Error inserting block %d into database: %v", i, err)
	// 		continue
	// 	}
	// }
}
