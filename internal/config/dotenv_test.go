package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDotEnv_ParsesKeyValuePairs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "IBUDDY_TEST_FOO=bar\n# a comment\n\nIBUDDY_TEST_BAZ=\"quoted\"\nIBUDDY_TEST_QUX='single'\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	t.Cleanup(func() {
		os.Unsetenv("IBUDDY_TEST_FOO")
		os.Unsetenv("IBUDDY_TEST_BAZ")
		os.Unsetenv("IBUDDY_TEST_QUX")
	})

	require.NoError(t, loadDotEnv(path))

	assert.Equal(t, "bar", os.Getenv("IBUDDY_TEST_FOO"))
	assert.Equal(t, "quoted", os.Getenv("IBUDDY_TEST_BAZ"))
	assert.Equal(t, "single", os.Getenv("IBUDDY_TEST_QUX"))
}

func TestLoadDotEnv_DoesNotOverrideExistingEnv(t *testing.T) {
	t.Setenv("IBUDDY_TEST_FOO", "fromenv")

	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	require.NoError(t, os.WriteFile(path, []byte("IBUDDY_TEST_FOO=fromfile\n"), 0o600))

	require.NoError(t, loadDotEnv(path))

	assert.Equal(t, "fromenv", os.Getenv("IBUDDY_TEST_FOO"))
}

func TestLoadDotEnv_MissingFileIsNotAnError(t *testing.T) {
	err := loadDotEnv(filepath.Join(t.TempDir(), "does-not-exist.env"))

	assert.NoError(t, err)
}
