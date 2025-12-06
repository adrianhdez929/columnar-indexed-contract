package database

import (
	"database/sql"

	bcTypes "columnar-indexed-contracts/blockchain"
)

type TableName string

const (
	TransactionTable      TableName = "TransactionData"
	EventTable            TableName = "EventData"
	TransactionEventTable TableName = "TransactionEvent"
	BlockTable            TableName = "BlockData"
)

type DbConnector interface {
	Db() *sql.DB
}

type DbManager interface {
	Name() string
	ConfigureDb() error
	InsertBlock(block bcTypes.Block) error
	InsertTx(block bcTypes.Block, tx bcTypes.Transaction, to string, abiMgr bcTypes.AbiManager) error
	BatchInsert(blocks []bcTypes.Block, abiMgr bcTypes.AbiManager) error
	Query(query string) (*sql.Rows, error)
}
