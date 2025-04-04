package baseusecase

import (
	"log/slog"
	"reflect"
	"regexp"
	"strings"

	"github.com/krhubert/goclean/services/internal/baseusecase/internal"
)

// Archetype contains the set of base usecase properties that are used
// to initialize usecases.
//
// The struct is also embedded in BaseUsecase, so these properties are
// available on usecases directly.
type Archetype struct {
	// Logger is a structured logger.
	Logger *slog.Logger

	// Clocks returns a time generator to get the current time in UTC.
	Clock Clock

	// UoW is a unit of work that can be used to perform
	// multiple operations in a single transaction.
	UoW UnitOfWork
}

// NewArchetype returns a new archetype with the provided logger and clock.
func NewArchetype(logger *slog.Logger, clock Clock, uow UnitOfWork) *Archetype {
	return &Archetype{
		Logger: logger,
		Clock:  clock,
		UoW:    uow,
	}
}

// BaseUsecase is a struct that's meant to be embedded on "usecase-like" objects
// and which provides a number of convenient properties that are widely
// needed so that they don't have to be defined on every individual usecase
// and can easily be copied from each other.
type BaseUsecase struct {
	Archetype

	// Name is a name of the usecase. It should generally be
	// used to prefix all log lines the usecase emits.
	Name string
}

func (s *BaseUsecase) GetBaseUsecase(internal.NotForPublicUse) *BaseUsecase {
	return s
}

// WithBaseUsecase is an interface to a struct that embeds baseusecase. An
// implementation is provided automatically by BaseUsecase, and it's largely
// meant for internal use.
type WithBaseUsecase interface {
	GetBaseUsecase(internal.NotForPublicUse) *BaseUsecase
}

// Init initializes a base usecase from an archetype. It returns the same
// usecase that was passed into it for convenience.
func Init[Usecase WithBaseUsecase](archetype *Archetype, usecase Usecase) Usecase {
	baseusecase := usecase.GetBaseUsecase(internal.AllowInternalUse)

	baseusecase.Name = typeToName(usecase)
	baseusecase.Logger = archetype.Logger.With("usecase", baseusecase.Name)
	baseusecase.Clock = archetype.Clock
	baseusecase.UoW = archetype.UoW
	return usecase
}

// typeToName returns a name for the usecase based on its type.
func typeToName(t any) string {
	typ := reflect.TypeOf(t).Elem()
	return lastPkgPathSegment(typ.PkgPath()) + simplifyLogName(typ.Name())
}

// Takes a package path and extracts the last part of it to use in a usecase
// name for logging purposes.
func lastPkgPathSegment(pkgPath string) string {
	lastSlashIndex := strings.LastIndex(pkgPath, "/")
	if lastSlashIndex == -1 {
		return ""
	}

	lastPart := pkgPath[lastSlashIndex+1:]
	if lastPart == "" {
		return ""
	}

	return lastPart + "."
}

var stripGenericTypePathRE = regexp.MustCompile(`\[([\[\]\*]*).*/([^/]+)\]`)

// Simplifies the name of a Go type that uses generics for cleaner logging output.
//
// So this:
//
//	QueryCacher[[]*github.com/user/repo/internal/dbsqlc.JobCountByStateRow]
//
// Becomes this:
//
//	QueryCacher[[]*dbsqlc.JobCountByStateRow]
func simplifyLogName(name string) string {
	return stripGenericTypePathRE.ReplaceAllString(name, `[$1$2]`)
}
