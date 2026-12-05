package jsonschema

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A list under contains must hold at least one item that matches it: the
// schema is accepted when compiled, so it has to be checked as well.
func TestContains(t *testing.T) {
	t.Parallel()
	s := mustCompile(t, `{"type": "array", "contains": {"const": "done"}}`)
	require.NoError(t, check(t, s, `["open", "done"]`))
	err := check(t, s, `["open", "open"]`)
	require.ErrorContains(t, err, "none of its items matches the schema contains gives")
	require.ErrorContains(t, check(t, s, `[]`), "none of its items matches")
	require.NoError(t, check(t, mustCompile(t, `{"contains": {"const": 1}}`), `"not a list"`))
}
