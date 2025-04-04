package main

import (
	"fmt"

	"github.com/krhubert/goclean/pkg/std/assert"
	"github.com/krhubert/goclean/pkg/std/ptr"
	"github.com/krhubert/goclean/pkg/std/wrapy"
)

var Version = "v1.0.0"

func main() {
	_ = assert.ErrorContains
	ptr.To(2)
	fmt.Println(wrapy.New("x"))
}
