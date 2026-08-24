package model

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

// ID is a short opaque identifier used for entities and versions.
type ID string

var idMu sync.Mutex

// NewID returns a new random hex identifier (16 bytes).
func NewID() ID {
	var b [16]byte
	idMu.Lock()
	_, _ = rand.Read(b[:])
	idMu.Unlock()
	return ID(hex.EncodeToString(b[:]))
}
