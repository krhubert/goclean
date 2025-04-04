module github.com/krhubert/goclean/services/calendar

go 1.25.1

require (
	github.com/krhubert/goclean/pkg/std v0.0.0
	github.com/krhubert/goclean/services/internal v0.0.0-00010101000000-000000000000
)

require github.com/google/go-cmp v0.7.0 // indirect

replace github.com/krhubert/goclean/pkg/std => ../../pkg/std

replace github.com/krhubert/goclean/services/internal => ../internal
