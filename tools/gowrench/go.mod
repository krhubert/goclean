module github.com/krhubert/goclean/tools/gowrench

go 1.25.1

require (
	github.com/krhubert/goclean/pkg/ext v0.0.0
	github.com/krhubert/goclean/pkg/std v0.0.0
	github.com/krhubert/goclean/tools/internal v0.0.0
	golang.org/x/mod v0.38.0
)

replace github.com/krhubert/goclean/pkg/std => ../../pkg/std

replace github.com/krhubert/goclean/pkg/ext => ../../pkg/ext

replace github.com/krhubert/goclean/tools/internal => ../internal

require github.com/google/go-cmp v0.7.0 // indirect
