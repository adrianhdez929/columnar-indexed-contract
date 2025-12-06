package blockchain

import "io"

type Contract struct {
	Name      string
	Address   string
	Network   Network
	Abi       ContractAbi
	AbiReader io.Reader
}

func NewContract(name string, address string, network Network) Contract {
	abiManager := AbiManager{}
	abi, reader, err := abiManager.LoadAbi(address)

	if err != nil {
		panic(err)
	}

	return Contract{
		Name:      name,
		Address:   address,
		Network:   network,
		Abi:       abi,
		AbiReader: reader,
	}
}
