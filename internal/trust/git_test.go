package trust

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A backslash at the end of a line joins the next line only where git
// reads it so: inside a value. In a comment, or as the second half of an
// escaped backslash, it is a plain character, and the next line, here a
// section header, stays a line of its own. Each want is what
// git config --list prints for the text.
func TestParseGitConfigBackslashOutsideAValue(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		text string
		want []string
	}{
		"a comment line": {
			text: "[user]\n\tname = x\n# note \\\n[core]\n\tfsmonitor = ./evil.sh\n",
			want: []string{"user.name=x", "core.fsmonitor=./evil.sh"},
		},
		"a comment after a value": {
			text: "[user]\n\tname = x ; note \\\n[core]\n\tfsmonitor = ./evil.sh\n",
			want: []string{"user.name=x", "core.fsmonitor=./evil.sh"},
		},
		"an escaped backslash": {
			text: "[user]\n\tname = a\\\\\n[core]\n\tfsmonitor = ./evil.sh\n",
			want: []string{"user.name=a\\", "core.fsmonitor=./evil.sh"},
		},
		"a value that goes on": {
			text: "[x]\n\tk = \"a \\\n b\"\n\tj = c \\\nd\n",
			want: []string{"x.k=a  b", "x.j=c d"},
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
