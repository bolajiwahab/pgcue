package catalogue

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDependencyVersionSupport(t *testing.T) {
	for _, test := range []struct {
		dependency, version, wantErr string
	}{
		{PostgreSQLDependency, "14", ""},
		{PostgreSQLDependency, "18", ""},
		{
			PostgreSQLDependency, "13",
			"PostgreSQL 13 is unsupported; pgcue requires PostgreSQL 14 or later",
		},
		// Only major versions are supported for PostgreSQL, so a dotted version is rejected.
		{
			PostgreSQLDependency, "18.1",
			"PostgreSQL 18.1 is unsupported; pgcue requires PostgreSQL 14 or later",
		},
		{"pg_stat_statements", "1.5", ""},
		{"pg_stat_statements", "1.12", ""},
		{
			"pg_stat_statements", "1.4",
			"pg_stat_statements 1.4 is unsupported; pgcue requires pg_stat_statements 1.5 or later",
		},
		{"pg_buffercache", "1.3", ""},
		{
			"pg_buffercache", "latest",
			"pg_buffercache latest is unsupported; pgcue requires pg_buffercache 1.3 or later",
		},
	} {
		t.Run(test.dependency+"/"+test.version, func(t *testing.T) {
			err := CheckDependencyVersion(test.dependency, test.version)
			if test.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, test.wantErr)
		})
	}
}

// PostgreSQL's version comes from the connection, not from pg_extension, so it must
// never reach an extension lookup.
func TestExtensionDependencies(t *testing.T) {
	dependencies := []string{"pg_buffercache", PostgreSQLDependency, "pg_stat_statements"}

	require.Equal(t,
		[]string{"pg_buffercache", "pg_stat_statements"},
		ExtensionDependencies(dependencies),
	)
	require.Equal(t,
		[]string{"pg_buffercache", PostgreSQLDependency, "pg_stat_statements"},
		dependencies,
		"the caller's slice must not be modified",
	)
	require.Empty(t, ExtensionDependencies([]string{PostgreSQLDependency}))
	require.Empty(t, ExtensionDependencies(nil))
}

func TestCheckServerVersion(t *testing.T) {
	require.NoError(t, CheckServerVersion(MinimumPostgreSQLVersion))
	require.EqualError(
		t,
		CheckServerVersion(13),
		"PostgreSQL 13 is unsupported; pgcue requires PostgreSQL 14 or later",
	)
}
