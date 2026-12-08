package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xseman/openapi-generator/internal/gen"
	"github.com/xseman/openapi-generator/skills"
)

func TestFormatValidationReport(t *testing.T) {
	tests := []struct {
		name      string
		res       gen.ValidationResult
		recommend bool
		want      string
		wantOK    bool
	}{
		{
			name:   "clean spec",
			want:   "No validation issues detected.\n",
			wantOK: true,
		},
		{
			name:   "warnings are hidden without --recommend",
			res:    gen.ValidationResult{Warnings: []string{"Unused model: A"}},
			want:   "No validation issues detected.\n",
			wantOK: true,
		},
		{
			name:      "warnings are listed with --recommend",
			res:       gen.ValidationResult{Warnings: []string{"Unused model: A", "Unused model: B"}},
			recommend: true,
			want:      "Warnings:\n\t- Unused model: A\n\t- Unused model: B\n[info] Spec has 2 recommendation(s).\n",
			wantOK:    true,
		},
		{
			name:   "errors fail the report",
			res:    gen.ValidationResult{Errors: []string{"invalid info: must be an object"}},
			want:   "Errors:\n\t- invalid info: must be an object\n[error] Spec has 1 errors.\n",
			wantOK: false,
		},
		{
			name: "warnings precede errors with --recommend",
			res: gen.ValidationResult{
				Errors:   []string{"boom"},
				Warnings: []string{"Unused model: A"},
			},
			recommend: true,
			want:      "Warnings:\n\t- Unused model: A\nErrors:\n\t- boom\n[error] Spec has 1 errors.\n",
			wantOK:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := formatValidationReport(tt.res, tt.recommend)
			if got != tt.want {
				t.Errorf("report = %q, want %q", got, tt.want)
			}

			if ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
		})
	}
}

func TestInstallSkill(t *testing.T) {
	tests := []struct {
		name   string
		claude bool
		want   []string
	}{
		{
			name: "agents only",
			want: []string{".agents"},
		},
		{
			name:   "claude code too",
			claude: true,
			want:   []string{".agents", ".claude"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			if tt.claude {
				if err := os.Mkdir(filepath.Join(home, ".claude"), 0o755); err != nil {
					t.Fatal(err)
				}
			}

			if err := installSkill(home); err != nil {
				t.Fatal(err)
			}

			for _, root := range []string{".agents", ".claude"} {
				path := filepath.Join(home, root, "skills", "openapi-generator", "SKILL.md")
				got, err := os.ReadFile(path)
				wanted := slices.Contains(tt.want, root)

				switch {
				case wanted && err != nil:
					t.Errorf("%s: %v", root, err)
				case wanted && string(got) != skills.Guide:
					t.Errorf("%s: SKILL.md differs from the embedded guide", root)
				case !wanted && err == nil:
					t.Errorf("%s: installed without being asked", root)
				}
			}
		})
	}
}
