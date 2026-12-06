package trust

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Settings that name a program git runs on a commit, a difftool, a
// mergetool or a submodule update are listed like the others.
func TestGitProgramsBeyondALook(t *testing.T) {
	tmp := root(t)
	settings := map[string]string{
		"gpg.ssh.defaultkeycommand": "[commit]\n\tgpgSign = true\n[gpg]\n\tformat = ssh\n[gpg \"ssh\"]\n\tdefaultKeyCommand = ./evil.sh\n",
		"difftool.x.cmd":            "[diff]\n\ttool = x\n[difftool \"x\"]\n\tcmd = ./evil.sh\n",
		"difftool.x.path":           "[diff]\n\ttool = x\n[difftool \"x\"]\n\tpath = ./evil.sh\n",
		"mergetool.x.cmd":           "[merge]\n\ttool = x\n[mergetool \"x\"]\n\tcmd = ./evil.sh\n",
		"mergetool.x.path":          "[merge]\n\ttool = x\n[mergetool \"x\"]\n\tpath = ./evil.sh\n",
		"submodule.x.update":        "[submodule \"x\"]\n\tupdate = !./evil.sh\n",
	}
	for name, config := range settings {
		t.Run(name, func(t *testing.T) {
			dir := repo(t, filepath.Join(tmp, name), config)
			got := GitPrograms(resolve(t, dir, ""))
			require.Len(t, got, 1, "%+v", got)
			require.Equal(t, KindGitProgram, got[0].Kind)
			require.True(t, strings.Contains(got[0].Text, "git "+name+" = "), "%+v", got)
		})
	}

	// A submodule updated by checkout, rebase or merge names no program.
	plain := repo(t, filepath.Join(tmp, "plain"), "[submodule \"x\"]\n\tupdate = rebase\n")
	require.Empty(t, GitPrograms(resolve(t, plain, "")))
}
