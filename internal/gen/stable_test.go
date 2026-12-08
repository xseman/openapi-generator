package gen

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestGenerateStable generates every feature spec twice with every generator
// and requires identical trees: a map ranged without sorting reaches a file in
// a different order on the next run.
func TestGenerateStable(t *testing.T) {
	specs, err := filepath.Glob(filepath.Join("..", "..", "testdata", "specs", "feature", "*.yaml"))
	if err != nil || len(specs) == 0 {
		t.Fatalf("no feature specs: %v", err)
	}

	generators := []string{
		"dart-fetch",
		"go-fetch",
		"typescript-fetch",
	}

	for _, generatorName := range generators {
		for _, spec := range specs {
			name := generatorName + "/" + strings.TrimSuffix(filepath.Base(spec), ".yaml")

			t.Run(name, func(t *testing.T) {
				first := generateTree(t, spec, generatorName)
				second := generateTree(t, spec, generatorName)

				if !maps.Equal(first, second) {
					t.Errorf("output differs between runs in %v", differingFiles(first, second))
				}
			})
		}
	}
}

// generateTree generates spec into a new directory and returns its files by
// relative path.
func generateTree(t *testing.T, spec, generatorName string) map[string]string {
	t.Helper()

	out := t.TempDir()

	err := Generate(Options{
		InputSpec:      spec,
		OutputDir:      out,
		GeneratorName:  generatorName,
		SkipValidation: true,
	})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	tree := map[string]string{}

	err = filepath.WalkDir(out, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		relative, err := filepath.Rel(out, path)
		if err != nil {
			return err
		}

		tree[relative] = string(data)

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return tree
}

func differingFiles(first, second map[string]string) []string {
	var names []string

	for name := range maps.Keys(first) {
		if first[name] != second[name] {
			names = append(names, name)
		}
	}

	for name := range maps.Keys(second) {
		if _, ok := first[name]; !ok {
			names = append(names, name)
		}
	}

	slices.Sort(names)

	return names
}
