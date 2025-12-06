package statistics

import (
	"columnar-indexed-contracts/blockchain"
	"columnar-indexed-contracts/database"
	"fmt"
)

type StatisticsGenerator struct {
	contract   blockchain.Contract
	dbMan      database.DbManager
	statistics []Statistic
}

// total supply * price (on-chain marketcap)
// top transactions
// volumen
// holders

func NewStatisticsGenerator(contract blockchain.Contract, dbMan database.DbManager) *StatisticsGenerator {
	return &StatisticsGenerator{
		contract: contract,
		dbMan:    dbMan,
		statistics: []Statistic{
			NewTopTransfersStatistic(contract, dbMan),
			NewMarketCapStatistics(contract, dbMan, 1.01),
			NewVolumeStatistics(contract, dbMan, 1599745417, 1599882061),
		},
	}
}

func (g *StatisticsGenerator) getLatestBlock() int64 {
	rows, err := g.dbMan.Query("SELECT MAX(block) FROM contractdata.BlockData;")

	if err != nil {
		fmt.Printf("Error while retrieving latest block: %v\n", err)
		return -1
	}
	var latestBlock int64
	if rows.Next() {
		if err := rows.Scan(&latestBlock); err != nil {
			fmt.Printf("Error while scanning latest block: %v\n", err)
			return -1
		}
	} else {
		fmt.Println("No blocks found in the database.")
		return -1
	}
	defer rows.Close()
	if latestBlock < 0 {
		fmt.Println("Latest block number is negative, which is unexpected.")
		return -1
	}

	return latestBlock
}

func (g *StatisticsGenerator) Show() {
	fmt.Printf("Latests block indexed: %d\n", g.getLatestBlock())

	for _, stat := range g.statistics {
		fmt.Printf("%s:\n%s\n", stat.Name(), stat.Result())
	}
}
