package crypto

import (
	crand "crypto/rand"
	"encoding/binary"
)

func RandomBytes(length int) ([]byte, error) {
	value := make([]byte, length)
	if _, err := crand.Read(value); err != nil {
		return nil, err
	}
	return value, nil
}

func ConcatBytes(fields ...[]byte) []byte {
	totalLen := 0
	for _, f := range fields {
		totalLen += 4 + len(f)
	}

	res := make([]byte, totalLen)
	offset := 0
	for _, f := range fields {
		binary.BigEndian.PutUint32(res[offset:offset+4], uint32(len(f)))
		offset += 4
		copy(res[offset:], f)
		offset += len(f)
	}
	return res
}
