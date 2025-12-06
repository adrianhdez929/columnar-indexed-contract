package statistics

import (
	"columnar-indexed-contracts/blockchain"
	"columnar-indexed-contracts/database"
	"fmt"
	"log"
	"math/big"
)

type TopTransfersStatistic struct {
	maxCount int
	contract blockchain.Contract
	dbMan    database.DbManager
}

func NewTopTransfersStatistic(contract blockchain.Contract, dbMan database.DbManager) TopTransfersStatistic {
	return TopTransfersStatistic{
		maxCount: 10,
		contract: contract,
		dbMan:    dbMan,
	}
}

func (s TopTransfersStatistic) getTopTransfers() string {
	rows, err := s.dbMan.Query(fmt.Sprintf(`SELECT
		e.Arg1        AS from_addr,
		e.Arg2        AS to_addr,
		e.Arg3 	      AS amount,
		t.TxId
		FROM contractdata.TransactionEvent 	te
		JOIN contractdata.TransactionData   t ON t.TxId    = te.TxId
		JOIN contractdata.EventData         e ON e.EventId = te.EventId
		WHERE
		e.Name   = 'Transfer'
		AND t.ToAddr = '%s'
		ORDER BY
		CAST(e.Arg3 as HUGEINT) DESC
		LIMIT %d;`,
		s.contract.Address,
		s.maxCount,
	))

	if err != nil {
		log.Printf("Error while retrieving txs: %v", err)
		return ""
	}

	var res string
	index := 1

	for rows.Next() {
		var fromAddr string
		var toAddr string
		var amount string
		var txId string

		if err := rows.Scan(&fromAddr, &toAddr, &amount, &txId); err != nil {
			log.Printf("Error while scanning row: %v", err)
			continue
		}

		fromAddr = blockchain.TrimLeftPaddedAddress(fromAddr)
		toAddr = blockchain.TrimLeftPaddedAddress(toAddr)

		amountWei := new(big.Int)
		amountWei.SetString(amount, 10)
		etherDivisor := big.NewFloat(1e18)
		amountWeiFloat := new(big.Float).SetInt(amountWei)
		amountEtherFloat := new(big.Float).Quo(amountWeiFloat, etherDivisor)
		amountEtherStr := amountEtherFloat.Text('f', 18)

		res += fmt.Sprintf("%d: TxId: %s - From: %s -> To: %s | Amount: %s\n", index, txId, fromAddr, toAddr, amountEtherStr)
		index++
	}

	return res
}

func (s TopTransfersStatistic) Name() string {
	return fmt.Sprintf("Top %d Greater Value Transfers ", s.maxCount)
}

func (s TopTransfersStatistic) Result() string {
	return fmt.Sprintf("%s ", s.getTopTransfers())
}
