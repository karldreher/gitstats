package metrics

import "testing"

func TestConventionalTypeLabel(t *testing.T) {
	tests := []struct {
		name         string
		commitType   string
		conventional string
		want         string
	}{
		{"conventional feat", "feat", "true", "feat"},
		{"conventional fix", "fix", "true", "fix"},
		{"non-conventional", "undefined", "false", ""},
		{"unexpected conventional value", "feat", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ConventionalTypeLabel(tt.commitType, tt.conventional); got != tt.want {
				t.Errorf("ConventionalTypeLabel(%q, %q) = %q, want %q",
					tt.commitType, tt.conventional, got, tt.want)
			}
		})
	}
}
