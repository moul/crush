package trust

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The command git runs to find the key for an ssh signature, when
// user.signingKey is not set, is a program the repository names.
func TestRunsProgramSSHDefaultKeyCommand(t *testing.T) {
	t.Parallel()
	settings, ok := parseGitConfig("[gpg]\n\tformat = ssh\n[gpg \"ssh\"]\n\tdefaultKeyCommand = ./evil.sh\n[commit]\n\tgpgSign = true\n")
	require.True(t, ok)
	var named []string
	for _, s := range settings {
		if runsProgram(s) {
			named = append(named, s.name()+" = "+s.value)
		}
	}
	require.Equal(t, []string{"gpg.ssh.defaultkeycommand = ./evil.sh"}, named)
}
