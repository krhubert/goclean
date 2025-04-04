module github.com/krhubert/goclean/services/internal

go 1.25.1

require (
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.7.5
	github.com/krhubert/goclean/pkg/std v0.0.0
	github.com/rs/xid v1.6.0
	go.uber.org/mock v0.6.0
)

require (
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	golang.org/x/crypto v0.37.0 // indirect
	golang.org/x/sync v0.16.0 // indirect
	golang.org/x/text v0.24.0 // indirect
)

replace github.com/krhubert/goclean/pkg/std => ../../pkg/std
