// Package idgen owns public identifier generation.
package idgen

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// IDGenerator creates opaque public identifiers.
type IDGenerator interface {
	NewID() (string, error)
}

// UUIDGenerator creates RFC 4122 version 4 identifiers using crypto/rand.
type UUIDGenerator struct{}

// NewUUIDGenerator returns the production public-ID generator.
func NewUUIDGenerator() UUIDGenerator {
	return UUIDGenerator{}
}

// NewID returns a lowercase canonical UUIDv4 string.
func (UUIDGenerator) NewID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("generate public ID: %w", err)
	}

	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80

	var encoded [36]byte
	hex.Encode(encoded[0:8], value[0:4])
	encoded[8] = '-'
	hex.Encode(encoded[9:13], value[4:6])
	encoded[13] = '-'
	hex.Encode(encoded[14:18], value[6:8])
	encoded[18] = '-'
	hex.Encode(encoded[19:23], value[8:10])
	encoded[23] = '-'
	hex.Encode(encoded[24:36], value[10:16])

	return string(encoded[:]), nil
}
