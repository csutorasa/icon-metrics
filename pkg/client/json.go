package client

import (
	"encoding/json"
)

// Default body size is <1kB and each DP is <1kB.
// Each error should be <1kB.
// 1 MB should be a safe hard limit.
const maxReadBytes = 1024*1024 + 1

func unmarshalJsonBody[T any](body []byte) (*T, error) {
	if len(body) > maxReadBytes {
		return nil, &ErrHttpBodyUnmarshal{Cause: ErrBodyTooLong}
	}
	v := new(T)
	err := json.Unmarshal(body, v)
	if err != nil {
		return nil, &ErrHttpBodyUnmarshal{Cause: err}
	}
	return v, nil
}
