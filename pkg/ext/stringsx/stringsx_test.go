package stringsx

import (
	"testing"

	"github.com/krhubert/goclean/pkg/std/assert"
)

func TestConcat(t *testing.T) {
	// Test cases for the Concat function
	tests := []struct {
		input []string
		want  string
	}{
		{[]string{"a", "b"}, "a b"},
		{[]string{"", "b"}, "b"},
		{[]string{"a", "", "c"}, "a c"},
		{[]string{"", "", ""}, ""},
		{[]string{}, ""},
	}

	for _, test := range tests {
		got := Concat(test.input...)
		assert.Equal(t, got, test.want)
	}
}
