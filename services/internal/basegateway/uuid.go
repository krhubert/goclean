package basegateway

import (
	"github.com/krhubert/goclean/services/internal/baseusecase"

	"github.com/google/uuid"
)

// UUIDv7Gnerator generates an [uuid.UUID] ids.
type UUIDv7Gnerator struct {
	prefix string
}

var _ baseusecase.IdGenerator = (*UUIDv7Gnerator)(nil)

// NewUUIDGenerator creates a new UUID generator.
func NewUUIDGenerator() UUIDv7Gnerator {
	return UUIDv7Gnerator{}
}

func (g UUIDv7Gnerator) New() string {
	return uuid.Must(uuid.NewV7()).String()
}
