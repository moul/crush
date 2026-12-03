package trust

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A backslash at the end of a line joins the next line only where git
// joins it: in a value, and not when the backslash is itself escaped or
// stands in a comment. Otherwise a comment such as "# C:\" would hide the
// section header after it, and the settings under that header would be
// read as the previous section's. The wanted list is what
// git config --file --list prints for the same text.
func TestParseGitConfigBackslashAtLineEnd(t *testing.T) {
	t.Parallel()
	text := "[user]\n\tname = A\n# old path was C:\\\n[core]\n\tfsmonitor = ./a.sh\n" +
		"[user]\n\temail = x # C:\\\n[core]\n\tpager = ./b.sh\n" +
		"[user]\n\tdir = C:\\\\\n[core]\n\tsshCommand = ./c.sh\n" +
		"[user] ; c:\\\n[core]\n\thooksPath = ./d\n" +
		"[user]\n\tq = \"a\\\nb\"\n"
	settings, ok := parseGitConfig(text)
	require.True(t, ok)
	var got []string
	for _, s := range settings {
		got = append(got, s.name()+"="+s.value)
	}
	require.Equal(t, []string{
		"user.name=A", "core.fsmonitor=./a.sh",
		"user.email=x", "core.pager=./b.sh",
		`user.dir=C:\`, "core.sshcommand=./c.sh",
		"core.hookspath=./d",
		"user.q=ab",
	}, got)
}
