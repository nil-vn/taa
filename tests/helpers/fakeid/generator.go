package fakeid

import (
	"errors"
	"sync"
)

type Generator struct {
	mu          sync.Mutex
	identifiers []string
}

func New(identifiers ...string) *Generator {
	return &Generator{identifiers: append([]string(nil), identifiers...)}
}

func (generator *Generator) NewID() (string, error) {
	generator.mu.Lock()
	defer generator.mu.Unlock()

	if len(generator.identifiers) == 0 {
		return "", errors.New("fake ID generator is exhausted")
	}
	identifier := generator.identifiers[0]
	generator.identifiers = generator.identifiers[1:]
	return identifier, nil
}
