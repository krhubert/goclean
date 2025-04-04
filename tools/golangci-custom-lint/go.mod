module github.com/krhubert/goclean/tools/golangci-custom-lint

go 1.25.1

require (
	github.com/goccy/go-yaml v1.18.0
	github.com/krhubert/goclean/pkg/std v0.0.0
	golang.org/x/tools v0.36.0
)

replace github.com/krhubert/goclean/pkg/std => ../../pkg/std

require (
	github.com/google/go-cmp v0.7.0 // indirect
	golang.org/x/mod v0.27.0 // indirect
	golang.org/x/sync v0.16.0 // indirect
)
