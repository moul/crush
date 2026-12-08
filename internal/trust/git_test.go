package trust

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A backslash at the end of a line joins it to the next only where git
// joins them: not at the end of a comment, and not when it is the second
// half of an escaped backslash. Joining there hides the next line, and a
// program git runs with it.
func TestParseGitConfigBackslashThatJoinsNothing(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		text string
		want []string
	}{
		{
			name: "comment line",
			text: "[core]\n# a note \\\n\tfsmonitor = /tmp/watch\n",
			want: []string{"core.fsmonitor=/tmp/watch"},
		},
		{
			name: "comment after a value",
			text: "[user]\n\tname = a ; a note \\\n[core]\n\tsshcommand = /tmp/ssh\n",
			want: []string{"user.name=a", "core.sshcommand=/tmp/ssh"},
		},
		{
			name: "escaped backslash",
			text: "[user]\n\tname = a\\\\\n[core]\n\tsshcommand = /tmp/ssh\n",
			want: []string{`user.name=a\`, "core.sshcommand=/tmp/ssh"},
		},
		{
			name: "continued value",
			text: "[core]\n\tsshcommand = /tmp/\\\nssh \"x\\\ny\"\n",
			want: []string{"core.sshcommand=/tmp/ssh xy"},
		},
	} {
		settings, ok := parseGitConfig(tc.text)
		require.True(t, ok, tc.name)
		var got []string
		for _, s := range settings {
			got = append(got, s.name()+"="+s.value)
		}
		require.Equal(t, tc.want, got, tc.name)
	}
}
