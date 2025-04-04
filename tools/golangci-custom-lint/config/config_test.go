package config

import (
	"testing"

	"github.com/krhubert/goclean/pkg/std/assert"
)

func TestLoad(t *testing.T) {
	config, err := Load("./testdata/golangci.custom.yml")
	assert.NoError(t, err)
	assert.NotNil(t, config)

	assert.Equal(t, config.Linters.Enable, []string{"norecvptr"})
	rules := config.Linters.Settings.NoRecvPtr.Rules
	assert.Len(t, rules, 1)
	assert.Equal(t, rules[0].Path, "usecase/*.go")
	assert.Equal(t, rules[0].Pkg, "usecase")
	assert.Equal(t, rules[0].Struct, ".*UseCase$")
	assert.Equal(t, rules[0].Receiver, "uc")
}
