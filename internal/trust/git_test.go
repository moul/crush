package trust

import (
	"path/filepath"
	"strings"
	"testing"
)

// Settings of a repository's own that make git run a program from the
// commands an agent runs every day: git submodule update runs an update
// command written as "!command", and a commit signed with an ssh key and no
// user.signingKey runs gpg.ssh.defaultKeyCommand to find one.
func TestGitProgramsSubmoduleUpdateAndSSHKeyCommand(t *testing.T) {
	t.Parallel()
	tmp := root(t)
	settings := map[string]string{
		"submodule.s.update":        "[submodule \"s\"]\n\tupdate = !./evil.sh\n",
		"gpg.ssh.defaultkeycommand": "[gpg \"ssh\"]\n\tdefaultKeyCommand = ./evil.sh\n",
	}
	i := 0
	for name, config := range settings {
		i++
		dir := repo(t, filepath.Join(tmp, "r"+string(rune('a'+i))), config)
		got := GitPrograms(resolve(t, dir, ""))
		if len(got) != 1 || got[0].Kind != KindGitProgram || !strings.Contains(got[0].Text, "git "+name+" = ") || got[0].Line == 0 {
			t.Errorf("%s: %+v", name, got)
		}
	}

	// The update methods git carries out itself run no program.
	plain := repo(t, filepath.Join(tmp, "plain"), "[submodule \"s\"]\n\tupdate = rebase\n\turl = ../s\n")
	if got := GitPrograms(resolve(t, plain, "")); len(got) != 0 {
		t.Errorf("a submodule updated by rebase: %+v", got)
	}
}
