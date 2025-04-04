package strcase

import "testing"

func TestSnake(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"testCasE", "test_case"},
		{"TestCase", "test_case"},
		{"Test Case", "test_case"},
		{"Test-Case", "test-case"},
		{"Test?Case", "test?case"},
	}
	for _, tt := range tests {
		if want := Snake(tt.in); want != tt.want {
			t.Errorf("Snake(%q) = %q != %q)", tt.in, want, tt.want)
		}
	}
}
