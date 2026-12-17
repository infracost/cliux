package cliux_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Importing cliux must not probe the terminal, write, or change the
// environment: dram runs inside Claude Code hooks.
func TestImportDoesNothing(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "importcheck")
	build := exec.Command("go", "build", "-o", bin, "./internal/importcheck")
	build.Stderr = os.Stderr
	require.NoError(t, build.Run())

	env := []string{"HOME=" + dir, "PATH=/usr/bin:/bin", "TERM=xterm-256color"}
	envFile := filepath.Join(dir, "env")
	cmd := exec.Command(bin, envFile)
	cmd.Env = env
	got, err := cmd.CombinedOutput()
	require.NoError(t, err)
	assert.Empty(t, string(got), "importing wrote output")

	after, err := os.ReadFile(envFile)
	require.NoError(t, err)
	sort.Strings(env)
	assert.Equal(t, strings.Join(env, "\n"), string(after), "importing changed the environment")
}
