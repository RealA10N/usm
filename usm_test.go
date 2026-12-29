package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCLIOptimizationChain(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "usm")
	log, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput()
	require.NoError(t, err, "%s", log)

	// SSA gives the two assignments distinct names. Only then can DCE
	// remove the overwritten value while preserving the second definition.
	const input = `func $64 @main {
.entry
	$64 %x = $64 #1
	%x = $64 #2
	ret %x
}
`
	const optimized = `func $64 @main {
.entry
	$64 %x_1 = $64 #2
	ret %x_1
}
`

	for _, tc := range []struct {
		name   string
		passes []string
	}{
		{"aliases", []string{"ssa", "dce"}},
		{"full names", []string{"static-single-assignment", "dead-code-elimination"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A USM-to-USM chain writes back to the input path.
			path := filepath.Join(t.TempDir(), "program.usm")
			require.NoError(t, os.WriteFile(path, []byte(input), 0600))
			args := append([]string{path}, tc.passes...)
			log, err := exec.Command(binary, args...).CombinedOutput()
			require.NoError(t, err, "%s", log)

			output, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Equal(t, optimized, string(output))
		})
	}

	t.Run("invalid second pass leaves input intact", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "program.usm")
		require.NoError(t, os.WriteFile(path, []byte(input), 0600))
		log, err := exec.Command(binary, path, "ssa", "bogus").CombinedOutput()
		require.Error(t, err)
		require.Contains(t, string(log), `Transformation "bogus" not supported`)

		output, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, input, string(output))
	})
}
