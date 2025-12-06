package sources

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
)

type MoralisSource struct {
	apiKey     string
	baseUrl    string
	contract   string
	startBlock int
	endBlock   int
}

type MoralisTransfer struct {
	FromAddress string `json:"from_address"`
	ToAddress   string `json:"to_address"`
	Value       string `json:"value"` // string because it’s a big number
	TokenSymbol string `json:"token_symbol"`
}

type MoralisResponse struct {
	Cursor string            `json:cursor`
	Result []MoralisTransfer `json:"result"`
}

type CallResponse struct {
	Result string `json:"result"`
}

func NewMoralisSource(contract string, startBlock int, endBlock int) MoralisSource {
	return MoralisSource{
		apiKey:     "",
		baseUrl:    "https://deep-index.moralis.io/api/v2.2/",
		contract:   contract,
		startBlock: startBlock,
		endBlock:   endBlock,
	}
}

func (s *MoralisSource) GetTopTransfers() error {
	url := fmt.Sprintf("%s/erc20/%s/transfers?chain=bsc&limit=10&order=DESC&from_block=%d&to_block=%d", s.baseUrl, s.contract, s.startBlock, s.endBlock)

	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		return err
	}

	req.Header.Add("Accept", "application/json")
	req.Header.Add("X-API-Key", s.apiKey)

	res, err := http.DefaultClient.Do(req)

	if err != nil {
		return err
	}

	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)

	if err != nil {
		return err
	}

	fmt.Println(res)
	fmt.Println(string(body))

	return nil
}

func (s *MoralisSource) GetVolume() error {
	total := big.NewInt(0)
	cursor := "" // para paginado

	for {
		// Construir URL con cursor cuando exista
		url := fmt.Sprintf(
			"%s/erc20/%s/transfers?chain=bsc&from_block=%d&to_block=%d",
			s.baseUrl,
			s.contract,
			357879, //s.startBlock,
			403427, //s.endBlock,
		)

		if cursor != "" {
			url += "&cursor=" + cursor
		}

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return err
		}

		req.Header.Add("Accept", "application/json")
		req.Header.Add("X-API-Key", s.apiKey)

		res, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		body, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		var data MoralisResponse
		if err := json.Unmarshal(body, &data); err != nil {
			log.Fatalf("Error parsing JSON: %v", err)
		}

		// Sumar valores
		for _, t := range data.Result {
			v := new(big.Int)
			v.SetString(t.Value, 10)
			total.Add(total, v)
		}

		// Si no hay cursor → se acabó el paginado
		if data.Cursor == "" {
			break
		}

		// Usar el cursor para la siguiente página
		cursor = data.Cursor
	}

	fmt.Printf(
		"Total volume transferred between blocks %d-%d: %s (raw units)\n",
		s.startBlock,
		s.endBlock,
		total.String(),
	)

	return nil
}

func (s *MoralisSource) GetSupply() error {
	url := fmt.Sprintf("https://deep-index.moralis.io/api/v2.2/%s/function", s.contract)

	payload := map[string]interface{}{
		"function_name": "totalSupply",
		"abi": []map[string]interface{}{
			{
				"constant": true,
				"inputs":   []map[string]interface{}{},
				"name":     "totalSupply",
				"outputs": []map[string]interface{}{
					{"name": "", "type": "uint256"},
				},
				"stateMutability": "view",
				"type":            "function",
			},
		},
		"chain":    "bsc",
		"to_block": s.endBlock,
	}

	data, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(data))
	req.Header.Add("Accept", "application/json")
	req.Header.Add("X-API-Key", s.apiKey)
	req.Header.Add("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()

	body, _ := io.ReadAll(res.Body)

	if res.StatusCode != 200 {
		err = fmt.Errorf("error: %s", string(body))
		return err
	}

	fmt.Println(string(body))

	var resp CallResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		panic(err)
	}

	fmt.Println("Total Supply (raw):", resp.Result)

	return nil
}
