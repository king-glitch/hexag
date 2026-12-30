package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFindConflicts(t *testing.T) {
	dest := t.TempDir()
	files := []templateFile{
		{Path: "internal", IsDir: true},
		{Path: "internal/a.go"},
		{Path: ".gitignore"},
		{Path: "go.mod"},
	}
	write := func(path string) {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dest, path)), 0755))
		require.NoError(t, os.WriteFile(filepath.Join(dest, path), []byte("mine"), 0644))
	}
	check := func(path string) []string {
		conflicts, err := findConflicts(path, files)
		require.NoError(t, err)
		return conflicts
	}

	assert.Empty(t, check(filepath.Join(dest, "missing")))

	write("docs/plan.md")
	write("internal/mine.go")
	write(".gitignore")
	assert.Empty(t, check(dest))

	write("go.mod")
	write("internal/a.go")
	assert.Equal(t, []string{"internal/a.go", "go.mod"}, check(dest))

	require.NoError(t, os.RemoveAll(filepath.Join(dest, "internal")))
	write("internal")
	assert.Equal(t, []string{"internal", "go.mod"}, check(dest), "a file where a folder must go is a conflict")
}
