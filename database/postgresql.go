package database

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"

	bcTypes "columnar-indexed-contracts/blockchain"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type PostgresDbConnector struct {
	db *sql.DB
}

func NewPostgresDbConnector() (DbConnector, error) {
	db, err := sql.Open("pgx", "postgres://postgres:postgres@localhost:5432")

	return &PostgresDbConnector{db}, err
}

func (c *PostgresDbConnector) Db() *sql.DB {
	return c.db
}

type PostgresDbManager struct {
	connector DbConnector
	contract  bcTypes.Contract
}

func NewPostgresDbManager(contract bcTypes.Contract) (DbManager, error) {
	connector, err := NewPostgresDbConnector()

	return &PostgresDbManager{connector, contract}, err
}

func (m *PostgresDbManager) getTableName(table TableName) string {
	// We are assuming an static schema named contractdata
	return fmt.Sprintf("contractdata.%s", table)
}

func (m *PostgresDbManager) Name() string {
	return "Postgres"
}

func (m *PostgresDbManager) ConfigureDb() error {
	dbTx, err := m.connector.Db().Begin()

	if err != nil {
		return err
	}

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

	_, err = dbTx.Exec(fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s(EventId SERIAL PRIMARY KEY, Name VARCHAR(32), Arg1 VARCHAR(256), Arg2 VARCHAR(256), Arg3 VARCHAR(256));", m.getTableName(EventTable)))

	if err != nil {
		return err
	}

	_, err = dbTx.Exec(fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s(TxId VARCHAR(128) REFERENCES %s(TxId), EventId INT REFERENCES %s(EventId), PRIMARY KEY (TxId, EventId));", m.getTableName(TransactionEventTable), m.getTableName(TransactionTable), m.getTableName(EventTable)))

	if err != nil {
		return err
	}

	return dbTx.Commit()
}

func (m *PostgresDbManager) BatchInsert(blocks []bcTypes.Block, abiMgr bcTypes.AbiManager) error {
	dbTx, err := m.connector.Db().Begin()

	if err != nil {
		return err
	}

	for _, block := range blocks {
		timestamp := block.Time

		_, err = dbTx.Exec(fmt.Sprintf("INSERT INTO %s (Block, Blocktime) VALUES ($1, $2)", m.getTableName(BlockTable)), block.Number, int64(timestamp))

		if err != nil {
			dbTx.Rollback()
			return err
		}

		for _, tx := range block.Transactions {
			data := tx.Data
			var dataArg string

			if len(data) < 1024 {
				dataArg = fmt.Sprintf("%x", data)
			} else {
				dataArg = ""
				log.Printf("Data too long for tx %s, skipping data insertion", tx.Hash.Hex())
			}

			_, err = dbTx.Exec(
				fmt.Sprintf("INSERT INTO %s (TxId, FromAddr, ToAddr, Value, MethodSelector, Data, Gas, Block) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)", m.getTableName(TransactionTable)),
				tx.Hash.Hex(),
				tx.From,
				tx.To,
				tx.Value,
				fmt.Sprintf("%x", data[:4]),
				dataArg,
				strconv.FormatUint(tx.Gas, 10),
				block.Number,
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

				var eventId int
				switch len(event.Args) {
				case 0:
					err = dbTx.QueryRow(
						fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES ($1, $2, $3, $4) RETURNING eventid", m.getTableName(EventTable)),
						event.Name,
						"",
						"",
					).Scan(&eventId)

					if err != nil {
						log.Printf("Error inserting event: %v\n", err)
						return err
					}
				case 1:
					err = dbTx.QueryRow(
						fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES ($1, $2, $3, $4) RETURNING eventid", m.getTableName(EventTable)),
						event.Name,
						event.Args[0],
						"",
						"",
					).Scan(&eventId)
					if err != nil {
						log.Printf("Error inserting event: %v\n", err)
						return err
					}
				case 2:
					err = dbTx.QueryRow(
						fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES ($1, $2, $3, $4) RETURNING eventid", m.getTableName(EventTable)),
						event.Name,
						event.Args[0],
						event.Args[1],
						"",
					).Scan(&eventId)
					if err != nil {
						log.Printf("Error inserting event: %v\n", err)
						return err
					}
				case 3:
					err = dbTx.QueryRow(
						fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES ($1, $2, $3, $4) RETURNING eventid", m.getTableName(EventTable)),
						event.Name,
						event.Args[0],
						event.Args[1],
						event.Args[2],
					).Scan(&eventId)

					if err != nil {
						log.Printf("Error inserting event: %v\n", err)
						return err
					}
				}
				// eventId, err := res.LastInsertId()

				if err != nil {
					return err
				}

				_, err = dbTx.Exec(
					fmt.Sprintf("INSERT INTO %s (TxId, EventId) VALUES ($1, $2)", m.getTableName(TransactionEventTable)),
					tx.Hash.Hex(),
					eventId,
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

func (m *PostgresDbManager) InsertBlock(block bcTypes.Block) error {
	dbTx, err := m.connector.Db().Begin()

	if err != nil {
		return err
	}

	defer dbTx.Rollback()

	timestamp := block.Time

	_, err = dbTx.Exec(fmt.Sprintf("INSERT INTO %s (Block, Blocktime) VALUES ($1, $2)", m.getTableName(BlockTable)), block.Number, int64(timestamp))

	if err != nil {
		return err
	}

	err = dbTx.Commit()

	if err != nil {
		return err
	}

	return nil
}

func (m *PostgresDbManager) InsertTx(block bcTypes.Block, tx bcTypes.Transaction, to string, abiMgr bcTypes.AbiManager) error {
	data := tx.Data

	// TODO: check if tx already exists and skip

	dbTx, err := m.connector.Db().Begin()

	if err != nil {
		return err
	}

	defer dbTx.Rollback()

	var dataArg string

	if len(data) < 1024 {
		dataArg = fmt.Sprintf("%x", data)
	} else {
		dataArg = ""
		log.Printf("Data too long for tx %s, skipping data insertion", tx.Hash.Hex())
	}

	_, err = dbTx.Exec(
		fmt.Sprintf("INSERT INTO %s (TxId, FromAddr, ToAddr, Value, MethodSelector, Data, Gas, Block) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)", m.getTableName(TransactionTable)),
		tx.Hash.Hex(),
		tx.From,
		to,
		tx.Value,
		fmt.Sprintf("%x", data[:4]),
		dataArg,
		strconv.FormatUint(tx.Gas, 10),
		block.Number,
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

		var eventId int
		switch len(event.Args) {
		case 0:
			err = dbTx.QueryRow(
				fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES ($1, $2, $3, $4) RETURNING eventid", m.getTableName(EventTable)),
				event.Name,
				"",
				"",
			).Scan(&eventId)

			if err != nil {
				log.Printf("Error inserting event: %v\n", err)
				return err
			}
		case 1:
			err = dbTx.QueryRow(
				fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES ($1, $2, $3, $4) RETURNING eventid", m.getTableName(EventTable)),
				event.Name,
				event.Args[0],
				"",
				"",
			).Scan(&eventId)
			if err != nil {
				log.Printf("Error inserting event: %v\n", err)
				return err
			}
		case 2:
			err = dbTx.QueryRow(
				fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES ($1, $2, $3, $4) RETURNING eventid", m.getTableName(EventTable)),
				event.Name,
				event.Args[0],
				event.Args[1],
				"",
			).Scan(&eventId)
			if err != nil {
				log.Printf("Error inserting event: %v\n", err)
				return err
			}
		case 3:
			err = dbTx.QueryRow(
				fmt.Sprintf("INSERT INTO %s (Name, Arg1, Arg2, Arg3) VALUES ($1, $2, $3, $4) RETURNING eventid", m.getTableName(EventTable)),
				event.Name,
				event.Args[0],
				event.Args[1],
				event.Args[2],
			).Scan(&eventId)

			if err != nil {
				log.Printf("Error inserting event: %v\n", err)
				return err
			}
		}
		// eventId, err := res.LastInsertId()

		if err != nil {
			return err
		}

		_, err = dbTx.Exec(
			fmt.Sprintf("INSERT INTO %s (TxId, EventId) VALUES ($1, $2)", m.getTableName(TransactionEventTable)),
			tx.Hash.Hex(),
			eventId,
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

func (m *PostgresDbManager) Query(query string) (*sql.Rows, error) {
	return m.connector.Db().Query(query)
}
