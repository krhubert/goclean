package baseusecase

import (
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/krhubert/goclean/pkg/std/assert"
	"github.com/krhubert/goclean/services/internal/basegateway/basegatewaytest"
)

func TestInit(t *testing.T) {
	type Usecase struct {
		BaseUsecase

		uow UnitOfWork
	}

	archetype := NewArchetype(
		slog.New(slog.NewTextHandler(os.Stdout, nil)),
		basegatewaytest.NewClockStub(func() time.Time {
			return time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
		}),
		basegatewaytest.NewUnitOfWorkStubNop(),
	)

	uc := Init(archetype, &Usecase{
		uow: basegatewaytest.NewUnitOfWorkStubErr(errors.ErrUnsupported),
	})
	assert.NotNil(t, uc.Logger)
	assert.Equal(t, "baseusecase.Usecase", uc.Name)
	assert.ErrorContains(t, uc.uow.Execute(t.Context(), func() error { return nil }), errors.ErrUnsupported)
}

func TestLastPkgPathSegment(t *testing.T) {
	assert.Equal(t, lastPkgPathSegment("github.com/user/repo"), "repo.")
	assert.Equal(t, "usecase.", lastPkgPathSegment("github.com/user/repo/usecase"))
	assert.Empty(t, lastPkgPathSegment(""))
	assert.Empty(t, lastPkgPathSegment("/"))
}

func TestSimplifyLogName(t *testing.T) {
	assert.Equal(t, "NotGeneric", simplifyLogName("NotGeneric"))

	// Simplified for use during debugging. Real generics will tend to have
	// fully qualified paths and not look like this.
	assert.Equal(t, "Simple[int]", simplifyLogName("Simple[int]"))
	assert.Equal(t, "Simple[*int]", simplifyLogName("Simple[*int]"))
	assert.Equal(t, "Simple[[]int]", simplifyLogName("Simple[[]int]"))
	assert.Equal(t, "Simple[[]*int]", simplifyLogName("Simple[[]*int]"))

	// More realistic examples.
	assert.Equal(t, "QueryCacher[dbsqlc.JobCountByStateRow]", simplifyLogName("QueryCacher[github.com/riverqueue/riverui/internal/dbsqlc.JobCountByStateRow]"))
	assert.Equal(t, "QueryCacher[*dbsqlc.JobCountByStateRow]", simplifyLogName("QueryCacher[*github.com/riverqueue/riverui/internal/dbsqlc.JobCountByStateRow]"))
	assert.Equal(t, "QueryCacher[[]dbsqlc.JobCountByStateRow]", simplifyLogName("QueryCacher[[]github.com/riverqueue/riverui/internal/dbsqlc.JobCountByStateRow]"))
	assert.Equal(t, "QueryCacher[[]*dbsqlc.JobCountByStateRow]", simplifyLogName("QueryCacher[[]*github.com/riverqueue/riverui/internal/dbsqlc.JobCountByStateRow]"))
}
