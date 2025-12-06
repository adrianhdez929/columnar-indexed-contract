package blockchain

import (
	"fmt"
	"strings"
)

func TrimLeftPaddedAddress(address string) string {
	hex := strings.TrimPrefix(address, "0x")
	return fmt.Sprintf("0x%s", strings.TrimLeft(hex, "0"))
}
