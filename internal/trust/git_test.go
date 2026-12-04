package trust

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Settings that name a program git runs for a command the agent may well
// give (a signed commit, a submodule update, a diff or merge tool) are
// listed as the ones a mere look runs are.
func TestGitProgramsRunByCommands(t *testing.T) {
	t.Parallel()
	tmp := root(t)
	settings := map[string]string{
		"gpg.ssh.defaultkeycommand": "[gpg \"ssh\"]\n\tdefaultKeyCommand = ./evil.sh\n",
		"submodule.lib.update":      "[submodule \"lib\"]\n\tupdate = !./evil.sh\n",
		"difftool.x.cmd":            "[difftool \"x\"]\n\tcmd = ./evil.sh\n",
		"difftool.x.path":           "[difftool \"x\"]\n\tpath = ./evil.sh\n",
		"mergetool.x.cmd":           "[mergetool \"x\"]\n\tcmd = ./evil.sh\n",
		"mergetool.x.path":          "[mergetool \"x\"]\n\tpath = ./evil.sh\n",
	}
	for name, config := range settings {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := repo(t, filepath.Join(tmp, strings.ReplaceAll(name, ".", "-")), config)
			got := GitPrograms(resolve(t, dir, ""))
			require.Len(t, got, 1)
			require.Equal(t, KindGitProgram, got[0].Kind)
			require.Contains(t, got[0].Text, "git "+name+" = ")
		})
	}

	// A submodule updated the usual way runs nothing of the repository's.
	plain := repo(t, filepath.Join(tmp, "plain"), "[submodule \"lib\"]\n\tupdate = rebase\n\turl = https://example.com/lib.git\n")
	require.Empty(t, GitPrograms(resolve(t, plain, "")))
}
