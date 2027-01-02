package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEnvURLList(t *testing.T) {
	const name = "TEST_URL_LIST"

	t.Setenv(name, "http://localhost:8730/auth/callback")
	require.Equal(t, []string{"http://localhost:8730/auth/callback"}, EnvURLList(name))

	t.Setenv(name, "https://a.example/auth/callback, https://b.example/auth/callback")
	require.Equal(t, []string{"https://a.example/auth/callback", "https://b.example/auth/callback"}, EnvURLList(name))

	for _, invalid := range []string{"", "a.example/auth/callback", "https://a.example/auth/callback,"} {
		t.Setenv(name, invalid)
		require.Panics(t, func() { EnvURLList(name) }, invalid)
	}
}
