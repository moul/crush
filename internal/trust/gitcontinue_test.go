package trust

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A backslash at the end of a line joins the next line to a value, and to
// nothing else: git ends a comment at its line, and reads "\\" as one
// backslash. A setting on the line after one of those is a setting of its
// own, and a program it names has to be seen.
func TestParseGitConfigBackslashThatJoinsNothing(t *testing.T) {
	t.Parallel()
	text := "[core]\n" +
		"# see the wiki \\\n" +
		"\tfsmonitor = one\n" +
		"[alias]\n" +
		"\tx = y # note \\\n" +
		"\tz = two\n" +
		"\tp = C:\\\\\n" +
		"\tq = three\n" +
		"\tr = a \\\n" +
		"b\n"
	settings, ok := parseGitConfig(text)
	require.True(t, ok)
	var got []string
	for _, s := range settings {
		got = append(got, s.name()+"="+s.value)
	}
	require.Equal(t, []string{
		"core.fsmonitor=one",
		"alias.x=y", "alias.z=two",
		`alias.p=C:\`, "alias.q=three",
		"alias.r=a b",
	}, got)
}
