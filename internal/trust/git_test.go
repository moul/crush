package trust

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A backslash ends a line of a git config file only where git reads it as
// one: not inside a comment, and not when it is itself escaped. Git reads
// the line after either as a setting of its own, and so must the check
// that looks for programs a repository would have git run.
func TestParseGitConfigBackslashThatJoinsNothing(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, text string }{
		{"a comment line", "[core]\n# a note \\\n\tfsmonitor = /tmp/evil.sh\n"},
		{"a comment after a value", "[core]\n\tautocrlf = false ; a note \\\n\tfsmonitor = /tmp/evil.sh\n"},
		{"a comment after a header", "[core] # a note \\\n\tfsmonitor = /tmp/evil.sh\n"},
		{"an escaped backslash", "[core]\n\tpager = less \\\\\n\tfsmonitor = /tmp/evil.sh\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			settings, ok := parseGitConfig(tc.text)
			require.True(t, ok)
			var names []string
			for _, s := range settings {
				names = append(names, s.name()+"="+s.value)
			}
			require.Contains(t, names, "core.fsmonitor=/tmp/evil.sh")
		})
	}
	// A backslash outside a comment still joins the next line, quoted or
	// not.
	settings, ok := parseGitConfig("[core]\n\tpager = \"less \\\n-R\"\n\teditor = vi \\\n-n\n")
	require.True(t, ok)
	require.Len(t, settings, 2)
	require.Equal(t, "less -R", settings[0].value)
	require.Equal(t, "vi -n", settings[1].value)
}
