package statistics

import (
	"columnar-indexed-contracts/blockchain"
	"columnar-indexed-contracts/database"
	"fmt"
	"log"
	"math/big"
)

type VolumeStatistics struct {
	contract  blockchain.Contract
	dbMan     database.DbManager
	startTime int64
	endTime   int64
}

func NewVolumeStatistics(contract blockchain.Contract, dbMan database.DbManager, startTime, endTime int64) VolumeStatistics {
	return VolumeStatistics{
		contract:  contract,
		dbMan:     dbMan,
		startTime: startTime,
		endTime:   endTime,
	}
}

func (s VolumeStatistics) getVolumeBetweeen(start, end int64) (float64, error) {
	rows, err := s.dbMan.Query(fmt.Sprintf(`SELECT
		e.Arg1        AS from_addr,
		e.Arg2        AS to_addr,
		e.Arg3 	      AS amount,
		t.TxId
		FROM contractdata.TransactionEvent te
		JOIN contractdata.TransactionData   t ON t.TxId    = te.TxId
		JOIN contractdata.EventData         e ON e.EventId = te.EventId
		JOIN contractdata.BlockData         b ON b.Block   = t.Block
		WHERE
		e.Name   = 'Transfer'
		AND t.ToAddr = '%s'
		AND b.Blocktime >= %d
		AND b.Blocktime <= %d;`,
		s.contract.Address,
		start,
		end,
	))

	if err != nil {
		log.Printf("Error while retrieving txs: %v", err)
		return 0, err
	}

	onChainVolume := 0.0

	count := 0

	for rows.Next() {
		var fromAddr string
		var toAddr string
		var amount string
		var txId string

		if err := rows.Scan(&fromAddr, &toAddr, &amount, &txId); err != nil {
			log.Printf("Error while scanning row: %v", err)
			continue
		}

		count++

		amountWei := new(big.Int)
		amountWei.SetString(amount, 10)
		etherDivisor := big.NewFloat(1e18)
		amountWeiFloat := new(big.Float).SetInt(amountWei)
		amountEtherFloat := new(big.Float).Quo(amountWeiFloat, etherDivisor)

		finalAmount, _ := amountEtherFloat.Float64()
		onChainVolume += finalAmount
	}

	return onChainVolume, nil
}

func (s VolumeStatistics) Name() string {
	return fmt.Sprintf("Volume Statistics between %d and %d Unix time", s.startTime, s.endTime)
}

func (s VolumeStatistics) Result() string {
	totalVolume, err := s.getVolumeBetweeen(s.startTime, s.endTime)

	if err != nil {
		return "Error retrieving volume: " + err.Error()
	}

	return fmt.Sprintf("Total Volume: %f", totalVolume)
}
