package blockchain

import (
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
)

type ContractAbi struct {
	Abi       abi.ABI
	Functions []ContractAbiFunction
	Events    []ContractAbiFunction
}

func (abi ContractAbi) UnpackIntoMap(name string, data []byte) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	// Try direct match first
	err := abi.Abi.UnpackIntoMap(result, name, data)
	if err != nil {
		// If direct match fails, try case-insensitive match
		found := false
		for eventName := range abi.Abi.Events {
			if strings.EqualFold(eventName, name) {
				err = abi.Abi.UnpackIntoMap(result, eventName, data)
				if err == nil {
					found = true
					break
				}
			}
		}

		if !found {
			// List available events to help with debugging
			availableEvents := make([]string, 0, len(abi.Abi.Events))
			for eventName := range abi.Abi.Events {
				availableEvents = append(availableEvents, eventName)
			}
			return nil, fmt.Errorf("could not find event '%s'. Available events: %v", name, availableEvents)
		}
	}

	return result, nil
}
