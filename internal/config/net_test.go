package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A server that listens on every address is often named by the address it
// prints at start, http://0.0.0.0:8080, and a connection to the
// unspecified address goes to this machine.
func TestIsLocalUnspecifiedAddress(t *testing.T) {
	t.Parallel()
	for _, host := range []string{"0.0.0.0", "::", "::ffff:0.0.0.0"} {
		require.True(t, IsLocal(host), "IsLocal(%q)", host)
	}
}
