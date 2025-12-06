package main

import (
	"columnar-indexed-contracts/blockchain"
	"columnar-indexed-contracts/blockchain/loader"
	"columnar-indexed-contracts/comparison"
	"columnar-indexed-contracts/database"
	"columnar-indexed-contracts/sources"
	"columnar-indexed-contracts/statistics"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"time"
)

func setupLogging() {
	logFilename := "log.txt"
	logWriter, err := os.OpenFile(logFilename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, fs.ModePerm)

	if err != nil {
		log.Fatalf("Error while opening log file %s: %v", logFilename, err)
	}
	log.SetOutput(logWriter)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	log.SetPrefix("[MonetDB-Indexer] ")
}

func runDaemon(contract blockchain.Contract, dbMan database.DbManager, startBlock uint64) {
	fmt.Println("Starting daemon mode...")
	bcLoader := loader.NewBlockchainLoaderFactory().CreateLoader(contract.Network, contract.Address)

	// bcLoader.LoadBlocks(contract.Address)
	blocks, err := bcLoader.LoadBlocks(contract.Address, dbMan, startBlock, 100000)
	if err != nil {
		log.Fatalf("Error while loading blocks: %v", err)
	}

	err = bcLoader.DumpBlocksToFile(blocks)
	if err != nil {
		log.Fatalf("Error while dumping blocks to file: %v", err)
	}

	fmt.Printf("Loaded %d blocks\n", len(blocks))
	fmt.Println(time.Now())
}

func showStatistics(contract blockchain.Contract, dbMan database.DbManager) {
	fmt.Println("Showing statistics...")
	stats := statistics.NewStatisticsGenerator(contract, dbMan)
	stats.Show()
}

func showMoralisData(contract string) {
	source := sources.NewMoralisSource(contract, 357879, 457563)
	err := source.GetTopTransfers()

	if err != nil {
		log.Fatalf("error retrieving moralis data: %v", err)
		os.Exit(1)
	}

	err = source.GetVolume()

	if err != nil {
		log.Fatalf("error retrieving moralis data: %v", err)
		os.Exit(1)
	}

	// err = source.GetSupply()

	// if err != nil {
	// 	log.Fatalf("error retrieving moralis data: %v", err)
	// 	os.Exit(1)
	// }
}

func printUsage() {
	fmt.Println("Usage: go run main.go [command]")
	fmt.Println("Commands:")
	fmt.Println("  daemon     - Start blockchain data loading daemon")
	fmt.Println("  statistics - Show contract statistics")
	fmt.Println("  compare    - Run comparison")
}

func runCompare(contract blockchain.Contract) {
	bcLoader := loader.NewBlockchainLoaderFactory().CreateLoader(contract.Network, contract.Address)

	pgDbMan, err := database.NewPostgresDbManager(contract)

	if err != nil {
		log.Fatalf("error while instancing postgres db manager")
		os.Exit(1)
	}

	err = pgDbMan.ConfigureDb()

	if err != nil {
		log.Fatalf("error while configuring postgres db schema: %v", err)
		os.Exit(1)
	}

	monetDbMan, err := database.NewMonetDbManager(contract)

	if err != nil {
		log.Fatalf("error while instancing monet db manager")
		os.Exit(1)
	}

	managers := []database.DbManager{monetDbMan, pgDbMan}

	comparer := comparison.NewPerformanceComparer(bcLoader, contract)
	comparer.Compare(managers)
}

func main() {
	setupLogging()

	const usdtContractAddress = "0x55d398326f99059fF775485246999027B3197955"
	const contractCreationBlock uint64 = 176416 //357574
	// const contractCreationBlock uint64 = 3000330
	const usdtContractName = "USDT"
	const network = blockchain.BSC

	// Parse command-line flags
	daemonCmd := flag.NewFlagSet("daemon", flag.ExitOnError)
	daemonStartBlock := daemonCmd.Uint64("startBlock", contractCreationBlock, "Block number to start syncing from")

	statsCmd := flag.NewFlagSet("statistics", flag.ExitOnError)

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	// Initialize common resources
	contract := blockchain.NewContract(usdtContractName, usdtContractAddress, network)
	dbMan, err := database.NewMonetDbManager(contract)
	if err != nil {
		log.Fatalf("Error while creating NewDbManager: %v", err)
	}

	err = dbMan.ConfigureDb()
	if err != nil {
		log.Fatalf("Error while configuring database schema: %v", err)
	}

	// Handle commands
	switch os.Args[1] {
	case "daemon":
		err = daemonCmd.Parse(os.Args[2:])
		if err != nil {
			log.Fatalf("Error while parsing daemon command flags: %v", err)
		}
		runDaemon(contract, dbMan, *daemonStartBlock)
	case "statistics":
		err = statsCmd.Parse(os.Args[2:])
		if err != nil {
			log.Fatalf("Error while parsing statistics command flags: %v", err)
		}
		showStatistics(contract, dbMan)
	case "compare":
		err = statsCmd.Parse(os.Args[2:])
		if err != nil {
			log.Fatalf("Error while parsing compare command flags: %v", err)
		}
		runCompare(contract)
	case "moralis":
		if err != nil {
			log.Fatalf("Error while parsing compare command flags: %v", err)
		}
		showMoralisData(contract.Address)
	default:
		printUsage()
		os.Exit(1)
	}
}
