package blockchain

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"golang.org/x/crypto/sha3"
)

type AbiManager struct {
	ABI    ContractAbi
	Reader io.Reader
}

func NewAbiManager(contractAddress string) (AbiManager, error) {
	contractAbi, reader, err := AbiManager{}.LoadAbi(contractAddress)
	return AbiManager{
		ABI:    contractAbi,
		Reader: reader,
	}, err
}

func (m AbiManager) LoadAbi(contractAddress string) (ContractAbi, io.Reader, error) {
	abiReader, err := os.Open(fmt.Sprintf("./contract/%s.json", contractAddress))

	if err != nil {
		log.Printf("reading err")
		return ContractAbi{}, nil, err
	}

	var res []ContractAbiFunction

	content, err := io.ReadAll(abiReader)
	if err != nil {
		log.Printf("reading err")
		return ContractAbi{}, nil, err
	}

	err = json.Unmarshal(content, &res)
	if err != nil {
		log.Printf("%s", err)
		return ContractAbi{}, nil, err
	}

	var abiObj = ContractAbi{}

	for _, x := range res {
		if x.Type == "event" {
			abiObj.Events = append(abiObj.Events, x)
		} else {
			abiObj.Functions = append(abiObj.Functions, x)
		}
	}

	abiObj.Abi, err = abi.JSON(strings.NewReader(string(content)))

	if err != nil {
		log.Printf("%s", err)
		return ContractAbi{}, nil, err
	}

	_, err = abiReader.Seek(0, 0)

	if err != nil {
		log.Printf("%s", err)
		return ContractAbi{}, nil, err
	}

	return abiObj, abiReader, nil
}

func (m AbiManager) GetEventHash(name string) string {
	params := make([]string, 0)
	for _, x := range m.ABI.Events {
		if x.Name == name {
			for _, y := range x.Inputs {
				params = append(params, y.Type)
			}
		}
	}

	eventSignature := fmt.Sprintf("%s(%s)", name, strings.Join(params, ","))
	hashBytes := sha3.NewLegacyKeccak256() // or crypto.Keccak256 directly
	hashBytes.Write([]byte(eventSignature))
	sum := hashBytes.Sum(nil)
	hexStr := hex.EncodeToString(sum)
	//string(crypto.Keccak256([]byte(eventSignature)))
	return fmt.Sprintf("0x%s", hexStr)
}
