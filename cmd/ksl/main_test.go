package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sampleKSL = `
version 0.1
namespace rbac

public type principal {}

public type group {
	relation member: [Any principal]
}
`

func TestBuildRejectsUnsupportedSourceExtension(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "schema.txt")
	out := filepath.Join(dir, "schema.zed")
	require.NoError(t, os.WriteFile(source, []byte("not a schema"), 0644))

	err := build([]string{source}, &out)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), `unsupported source extension ".txt"`)
}

func TestCompileToILAndBuildRoundTrip(t *testing.T) {
	dir := t.TempDir()
	kslPath := filepath.Join(dir, "rbac.ksl")
	ilPath := filepath.Join(dir, "rbac.json")
	zedFromKSL := filepath.Join(dir, "from_ksl.zed")
	zedFromIL := filepath.Join(dir, "from_il.zed")
	require.NoError(t, os.WriteFile(kslPath, []byte(sampleKSL), 0644))

	require.NoError(t, compileToIL(kslPath, &ilPath))
	require.NoError(t, build([]string{kslPath}, &zedFromKSL))
	require.NoError(t, build([]string{ilPath}, &zedFromIL))

	fromKSL, err := os.ReadFile(zedFromKSL)
	require.NoError(t, err)
	fromIL, err := os.ReadFile(zedFromIL)
	require.NoError(t, err)

	assert.Contains(t, string(fromKSL), "definition rbac/group")
	assert.Equal(t, string(fromKSL), string(fromIL))
}

func TestFileOpenErrorsReturnErrorInsteadOfPanicking(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.ksl")
	valid := filepath.Join(dir, "rbac.ksl")
	require.NoError(t, os.WriteFile(valid, []byte(sampleKSL), 0644))

	unwritable := filepath.Join(dir, "no-such-dir", "out")
	out := filepath.Join(dir, "out")

	assert.Error(t, build([]string{missing}, &out))
	assert.Error(t, compileToIL(missing, &out))
	assert.Error(t, build([]string{valid}, &unwritable))
	assert.Error(t, compileToIL(valid, &unwritable))
}
