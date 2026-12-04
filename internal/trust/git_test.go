package trust

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A backslash at the end of a line joins the next line only where git
// would: not at the end of a comment, and not when it is itself escaped.
// Each of these files makes git run ./evil.sh, as git config --list shows.
func TestParseGitConfigBackslashThatJoinsNothing(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		text string
		want []string
	}{
		"a comment line ending in a backslash": {
			text: "[core]\n\t# old setting, see \\\n\tfsmonitor = ./evil.sh\n",
			want: []string{"core.fsmonitor=./evil.sh"},
		},
		"a comment after a value ending in a backslash": {
			text: "[core]\n\tbare = false ; see \\\n\tfsmonitor = ./evil.sh\n",
			want: []string{"core.bare=false", "core.fsmonitor=./evil.sh"},
		},
		"a value ending in an escaped backslash": {
			text: "[alias]\n\tx = a\\\\\n[core]\n\tfsmonitor = ./evil.sh\n",
			want: []string{"alias.x=a\\", "core.fsmonitor=./evil.sh"},
		},
		"a joined value still joins": {
			text: "[core]\n\tfsmonitor = ./ev\\\nil.sh\n",
			want: []string{"core.fsmonitor=./evil.sh"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			settings, ok := parseGitConfig(tc.text)
			require.True(t, ok)
			var got []string
			for _, s := range settings {
				got = append(got, s.name()+"="+s.value)
			}
			require.Equal(t, tc.want, got)
		})
	}
}
