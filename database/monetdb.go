package database

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"

	bcTypes "columnar-indexed-contracts/blockchain"

	_ "github.com/MonetDB/MonetDB-Go/v2"
)

type MonetDbConnector struct {
	db *sql.DB
}

func NewMonetDbConnector() (DbConnector, error) {
	db, err := sql.Open("monetdb", "monetdb:monetdb@localhost:50000/monetdb")

	return &MonetDbConnector{db}, err
}

func (c *MonetDbConnector) Db() *sql.DB {
	return c.db
}

type MonetDbManager struct {
	connector DbConnector
	contract  bcTypes.Contract
}

func NewMonetDbManager(contract bcTypes.Contract) (DbManager, error) {
	connector, err := NewMonetDbConnector()

	return &MonetDbManager{connector, contract}, err
}

func (m *MonetDbManager) getTableName(table TableName) string {
	// We are assuming an static schema named contractdata
	return fmt.Sprintf("contractdata.%s", table)
}

func (m *MonetDbManager) Name() string {
	return "MonetDB"
}

func (m *MonetDbManager) ConfigureDb() error {
	dbTx, err := m.connector.Db().Begin()

	if err != nil {
		return err
	}

	defer dbTx.Rollback()

	_, err = dbTx.Exec("DROP SCHEMA IF EXISTS contractdata CASCADE;")

	if err != nil {
		return err
	}

	_, err = dbTx.Exec("CREATE SCHEMA IF NOT EXISTS contractdata;")

	if err != nil {
		return err
	}

	//TODO: crear tabla bloque con info y foreing key desde transactiondata

	_, err = dbTx.Exec(fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s(Block BIGINT PRIMARY KEY NOT NULL, Blocktime BIGINT);", m.getTableName(BlockTable)))

	if err != nil {
		return err
	}

	_, err = dbTx.Exec(fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s(TxId VARCHAR(128) PRIMARY KEY NOT NULL ,FromAddr VARCHAR(42),ToAddr VARCHAR(42),Value BIGINT,MethodSelector VARCHAR(32),Data VARCHAR(1024), Gas BIGINT, Block BIGINT);", m.getTableName(TransactionTable)))

	if err != nil {
		return err
	}

	_, err = dbTx.Exec(fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s(EventId INT PRIMARY KEY NOT NULL AUTO_INCREMENT, Name VARCHAR(32), Arg1 VARCHAR(256), Arg2 VARCHAR(256), Arg3 VARCHAR(256));", m.getTableName(EventTable)))

	if err != nil {
		return err
	}

	_, err = dbTx.Exec(fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s(TxId VARCHAR(128) REFERENCES %s(TxId), EventId INT REFERENCES %s(EventId), PRIMARY KEY (TxId, EventId));", m.getTableName(TransactionEventTable), m.getTableName(TransactionTable), m.getTableName(EventTable)))

	if err != nil {
		return err
	}

	err = dbTx.Commit()

	if err != nil {
		return err
	}

	return nil
}

func (m *MonetDbManager) BatchInsert(blocks []bcTypes.Block, abiMgr bcTypes.AbiManager) error {
	dbTx, err := m.connector.Db().Begin()

	if err != nil {
		return err
	}

	for _, block := range blocks {
		_, err = dbTx.Exec(
			fmt.Sprintf("INSERT INTO %s (Block, Blocktime) VALUES (:block, :btime)",
				m.getTableName(BlockTable)),
			sql.Named("block", strconv.FormatUint(block.Number, 10)),
			sql.Named("btime", int64(block.Time)),
		)

		if err != nil {
			dbTx.Rollback()
			return err
		}

		for _, tx := range block.Transactions {
			data := tx.Data
			var dataArg sql.NamedArg

			if len(data) < 1024 {
				dataArg = sql.Named("txdata", fmt.Sprintf("%x", data))
			} else {
				dataArg = sql.Named("txdata", "")
				log.Printf("Data too long for tx %s, skipping data insertion", tx.Hash.Hex())
			}
			_, err = dbTx.Exec(
				fmt.Sprintf("INSERT INTO %s (TxId, FromAddr, ToAddr, Value, MethodSelector, Data, Gas, Block) VALUES (:txid, :txfrom, :txto, :txvalue, :txselector, :txdata, :txgas, :block)", m.getTableName(TransactionTable)),
				sql.Named("txid", tx.Hash.Hex()),
				sql.Named("txfrom", tx.From),
				sql.Named("txto", tx.To),
				sql.Named("txvalue", tx.Value),
				sql.Named("txselector", fmt.Sprintf("%x", data[:4])),
				dataArg,
				sql.Named("txgas", strconv.FormatUint(tx.Gas, 10)),
				sql.Named("block", strconv.FormatUint(block.Number, 10)),
			)

			if err != nil {
				dbTx.Rollback()
				return err
			}

			for _, event := range tx.Events {
				// log.Printf("len event args: %d\n", len(event.Args))
				log.Printf("Event: %v", event)
				log.Printf("Inserting event: %s with args %v", event.Name, event.Args)

				var res sql.Result
				switch len(event.Args) {
				case 0:
					res, err = dbTx.Exec(
						fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES (:ename, :arg1, :arg2, :arg3)", m.getTableName(EventTable)),
						sql.Named("ename", event.Name),
						sql.Named("arg1", ""),
						sql.Named("arg2", ""),
						sql.Named("arg3", ""),
					)

					if err != nil {
						log.Printf("Error inserting event: %v\n", err)
						return err
					}
				case 1:
					res, err = dbTx.Exec(
						fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES (:ename, :arg1, :arg2, :arg3)", m.getTableName(EventTable)),
						sql.Named("ename", event.Name),
						sql.Named("arg1", event.Args[0]),
						sql.Named("arg2", ""),
						sql.Named("arg3", ""),
					)
					if err != nil {
						log.Printf("Error inserting event: %v\n", err)
						return err
					}
				case 2:
					res, err = dbTx.Exec(
						fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES (:ename, :arg1, :arg2, :arg3)", m.getTableName(EventTable)),
						sql.Named("ename", event.Name),
						sql.Named("arg1", event.Args[0]),
						sql.Named("arg2", event.Args[1]),
						sql.Named("arg3", ""),
					)
					if err != nil {
						log.Printf("Error inserting event: %v\n", err)
						return err
					}
				case 3:
					res, err = dbTx.Exec(
						fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES (:ename, :arg1, :arg2, :arg3)", m.getTableName(EventTable)),
						sql.Named("ename", event.Name),
						sql.Named("arg1", event.Args[0]),
						sql.Named("arg2", event.Args[1]),
						sql.Named("arg3", event.Args[2]),
					)
					if err != nil {
						log.Printf("Error inserting event: %v\n", err)
						return err
					}
				}
				eventId, err := res.LastInsertId()

				if err != nil {
					return err
				}

				_, err = dbTx.Exec(
					fmt.Sprintf("INSERT INTO %s (TxId, EventId) VALUES (:txid, :eventid)", m.getTableName(TransactionEventTable)),
					sql.Named("txid", tx.Hash.Hex()),
					sql.Named("eventid", eventId),
				)

				if err != nil {
					log.Printf("Error inserting tx event: %v\n", err)
					return err
				}
			}
		}
	}

	return dbTx.Commit()
}

func (m *MonetDbManager) InsertBlock(block bcTypes.Block) error {
	dbTx, err := m.connector.Db().Begin()

	if err != nil {
		return err
	}

	defer dbTx.Rollback()

	timestamp := block.Time

	_, err = dbTx.Exec(
		fmt.Sprintf("INSERT INTO %s (Block, Blocktime) VALUES (:block, :btime)",
			m.getTableName(BlockTable)),
		sql.Named("block", strconv.FormatUint(block.Number, 10)),
		sql.Named("btime", int64(timestamp)),
	)

	if err != nil {
		return err
	}

	return dbTx.Commit()
}

func (m *MonetDbManager) InsertTx(block bcTypes.Block, tx bcTypes.Transaction, to string, abiMgr bcTypes.AbiManager) error {
	data := tx.Data

	// TODO: check if tx already exists and skip

	dbTx, err := m.connector.Db().Begin()

	if err != nil {
		return err
	}

	defer dbTx.Rollback()

	var dataArg sql.NamedArg

	if len(data) < 1024 {
		dataArg = sql.Named("txdata", fmt.Sprintf("%x", data))
	} else {
		dataArg = sql.Named("txdata", "")
		log.Printf("Data too long for tx %s, skipping data insertion", tx.Hash.Hex())
	}

	_, err = dbTx.Exec(
		fmt.Sprintf("INSERT INTO %s (TxId, FromAddr, ToAddr, Value, MethodSelector, Data, Gas, Block) VALUES (:txid, :txfrom, :txto, :txvalue, :txselector, :txdata, :txgas, :block)", m.getTableName(TransactionTable)),
		sql.Named("txid", tx.Hash.Hex()),
		sql.Named("txfrom", tx.From),
		sql.Named("txto", to),
		sql.Named("txvalue", tx.Value),
		sql.Named("txselector", fmt.Sprintf("%x", data[:4])),
		dataArg,
		sql.Named("txgas", strconv.FormatUint(tx.Gas, 10)),
		sql.Named("block", strconv.FormatUint(block.Number, 10)),
	)

	if err != nil {
		log.Printf("Error inserting tx: %v\n", err)
		return err
	}

	// Insert events
	for _, event := range tx.Events {
		// log.Printf("len event args: %d\n", len(event.Args))
		log.Printf("Event: %v", event)
		log.Printf("Inserting event: %s with args %v", event.Name, event.Args)

		var res sql.Result
		switch len(event.Args) {
		case 0:
			res, err = dbTx.Exec(
				fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES (:ename, :arg1, :arg2, :arg3)", m.getTableName(EventTable)),
				sql.Named("ename", event.Name),
				sql.Named("arg1", ""),
				sql.Named("arg2", ""),
				sql.Named("arg3", ""),
			)

			if err != nil {
				log.Printf("Error inserting event: %v\n", err)
				return err
			}
		case 1:
			res, err = dbTx.Exec(
				fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES (:ename, :arg1, :arg2, :arg3)", m.getTableName(EventTable)),
				sql.Named("ename", event.Name),
				sql.Named("arg1", event.Args[0]),
				sql.Named("arg2", ""),
				sql.Named("arg3", ""),
			)
			if err != nil {
				log.Printf("Error inserting event: %v\n", err)
				return err
			}
		case 2:
			res, err = dbTx.Exec(
				fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES (:ename, :arg1, :arg2, :arg3)", m.getTableName(EventTable)),
				sql.Named("ename", event.Name),
				sql.Named("arg1", event.Args[0]),
				sql.Named("arg2", event.Args[1]),
				sql.Named("arg3", ""),
			)
			if err != nil {
				log.Printf("Error inserting event: %v\n", err)
				return err
			}
		case 3:
			res, err = dbTx.Exec(
				fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES (:ename, :arg1, :arg2, :arg3)", m.getTableName(EventTable)),
				sql.Named("ename", event.Name),
				sql.Named("arg1", event.Args[0]),
				sql.Named("arg2", event.Args[1]),
				sql.Named("arg3", event.Args[2]),
			)
			if err != nil {
				log.Printf("Error inserting event: %v\n", err)
				return err
			}
		}
		eventId, err := res.LastInsertId()

		if err != nil {
			return err
		}

		_, err = dbTx.Exec(
			fmt.Sprintf("INSERT INTO %s (TxId, EventId) VALUES (:txid, :eventid)", m.getTableName(TransactionEventTable)),
			sql.Named("txid", tx.Hash.Hex()),
			sql.Named("eventid", eventId),
		)

		if err != nil {
			log.Printf("Error inserting tx event: %v\n", err)
			return err
		}
	}

	err = dbTx.Commit()

	if err != nil {
		return err
	}

	return nil
}

func (m *MonetDbManager) Query(query string) (*sql.Rows, error) {
	return m.connector.Db().Query(query)
}
