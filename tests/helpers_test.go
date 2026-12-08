package tests

import (
	"errors"

	"github.com/ethereum/go-ethereum/common/hexutil"
)

// revertData extracts the ABI-encoded revert payload from an eth_call error.
func revertData(err error) []byte {
	var de interface{ ErrorData() interface{} }
	if errors.As(err, &de) {
		if s, ok := de.ErrorData().(string); ok {
			if b, e := hexutil.Decode(s); e == nil {
				return b
			}
		}
	}
	return nil
}
