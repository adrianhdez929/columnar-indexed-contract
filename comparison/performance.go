package comparison

import (
	"columnar-indexed-contracts/blockchain"
	"columnar-indexed-contracts/blockchain/loader"
	"columnar-indexed-contracts/database"
	"columnar-indexed-contracts/statistics"
	"fmt"
	"log"
	"time"
)

type PerformanceComparer struct {
	blockLoader loader.BlockchainLoader
	contract    blockchain.Contract
}

func NewPerformanceComparer(bcLoader loader.BlockchainLoader, contract blockchain.Contract) PerformanceComparer {
	return PerformanceComparer{
		blockLoader: bcLoader,
		contract:    contract,
	}
}

func (pc PerformanceComparer) Compare(managers []database.DbManager) error {
	blocks, err := pc.blockLoader.LoadBlocksFromFile()

	if err != nil {
		return err
	}

	for _, mgr := range managers {
		startTime := time.Now()

		if mgr.Name() == "MonetDB" {

			batchSize := 100
			i := 0

			for i < len(blocks)/batchSize {
				err = mgr.BatchInsert(blocks[i*batchSize:(i+1)*batchSize], pc.blockLoader.AbiManager())

				if err != nil {
					log.Fatalf("%v", fmt.Errorf("error while populating %s database: %v", mgr.Name(), err))
					continue
				}
				i++
			}
		} else {
			err = mgr.BatchInsert(blocks, pc.blockLoader.AbiManager())

			if err != nil {
				log.Fatalf("%v", fmt.Errorf("error while populating %s database: %v", mgr.Name(), err))
				continue
			}
		}

		deltaTime := time.Since(startTime)

		fmt.Printf("elapsed time for %s insertion: %s\n", mgr.Name(), deltaTime)
		// Compare insertion

		statsGen := statistics.NewStatisticsGenerator(pc.contract, mgr)

		startTime = time.Now()
		statsGen.Show()

		deltaTime = time.Since(startTime)

		fmt.Printf("elapsed time for %s queries: %s\n", mgr.Name(), deltaTime)
		// Compare querying
	}

	return nil
}
