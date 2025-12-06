package statistics

import (
	"columnar-indexed-contracts/blockchain"
	"columnar-indexed-contracts/database"
	"fmt"
	"log"
	"math/big"
)

type MarketCapStatistics struct {
	price    float64
	contract blockchain.Contract
	dbMan    database.DbManager
}

func NewMarketCapStatistics(contract blockchain.Contract, dbMan database.DbManager, price float64) MarketCapStatistics {
	return MarketCapStatistics{
		contract: contract,
		dbMan:    dbMan,
		price:    price,
	}
}

func (s MarketCapStatistics) getTotalSupply() (float64, error) {
	rows, err := s.dbMan.Query(fmt.Sprintf(`SELECT
		e.Arg1        AS from_addr,
		e.Arg2        AS to_addr,
		e.Arg3 	      AS amount,
		t.TxId
		FROM contractdata.TransactionEvent te
		JOIN contractdata.TransactionData   t ON t.TxId    = te.TxId
		JOIN contractdata.EventData         e ON e.EventId = te.EventId
		WHERE
		e.Name   = 'Transfer'
		AND t.ToAddr = '%s'
		AND e.Arg1 = '0x0000000000000000000000000000000000000000000000000000000000000000';`,
		s.contract.Address,
	))

	if err != nil {
		log.Printf("Error while retrieving txs: %v", err)
		return 0, err
	}

	totalSupply := 0.0

	for rows.Next() {
		var fromAddr string
		var toAddr string
		var amount string
		var txId string

		if err := rows.Scan(&fromAddr, &toAddr, &amount, &txId); err != nil {
			log.Printf("Error while scanning row: %v", err)
			continue
		}

		amountWei := new(big.Int)
		amountWei.SetString(amount, 10)
		etherDivisor := big.NewFloat(1e18)
		amountWeiFloat := new(big.Float).SetInt(amountWei)
		amountEtherFloat := new(big.Float).Quo(amountWeiFloat, etherDivisor)

		finalAmount, _ := amountEtherFloat.Float64()
		totalSupply += finalAmount
	}

	return totalSupply, nil
}

func (s MarketCapStatistics) Name() string {
	return "On Chain Market Cap at price " + fmt.Sprintf("%f USD", s.price)
}

func (s MarketCapStatistics) Result() string {
	totalSupply, err := s.getTotalSupply()
	if err != nil {
		return "Error retrieving total supply: " + err.Error()
	}

	marketCap := totalSupply * s.price
	return fmt.Sprintf("Market Cap: %f USD", marketCap)
}
