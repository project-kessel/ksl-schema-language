package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildRejectsUnsupportedSourceExtension(t *testing.T) {
	source := filepath.Join(t.TempDir(), "schema.txt")
	require.NoError(t, os.WriteFile(source, []byte("not a schema"), 0644))

	err := build([]string{source}, nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), `unsupported source extension ".txt"`)
}
