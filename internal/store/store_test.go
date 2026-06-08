package store

import "testing"

func TestValidSchema(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{"simple", "chorely", true},
		{"leading underscore", "_internal", true},
		{"with digits", "schema123", true},
		{"single letter", "s", true},
		{"uppercase", "Public", true},
		{"empty", "", false},
		{"leading digit", "1schema", false},
		{"hyphen", "chore-ly", false},
		{"space", "chore ly", false},
		{"semicolon injection", "public; drop table users", false},
		{"quote", `pub"lic`, false},
		{"dot qualified", "app.public", false},
		{"trailing whitespace", "public ", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := validSchema(tc.input); got != tc.want {
				t.Errorf("validSchema(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}
