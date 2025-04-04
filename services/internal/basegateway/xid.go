package basegateway

import (
	"github.com/krhubert/goclean/services/internal/baseusecase"
	"github.com/rs/xid"
)

// XIDGenerator generates an [xid.ID] ids.
type XIDGenerator struct{}

var _ baseusecase.IdGenerator = (*XIDGenerator)(nil)

// NewXIDGenerator creates a new [xid.ID] generator.
func NewXIDGenerator() XIDGenerator {
	return XIDGenerator{}
}

func (g XIDGenerator) New() string {
	return xid.New().String()
}
