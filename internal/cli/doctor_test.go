package cli

import (
	"net"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bolajiwahab/pgcue/internal/pgcue"
	"github.com/bolajiwahab/pgcue/internal/postgres"
	"github.com/bolajiwahab/pgcue/internal/testutil"
)

func TestDoctorExtensions(t *testing.T) {
	for _, test := range []struct {
		name, version, want string
	}{
		{"missing", "", "! pg_stat_statements is not installed; unavailable: statements.top"},
		{"newer", "1.10", "✓ pg_stat_statements 1.10 is supported"},
		{"unsupported", "1.4", "! pg_stat_statements 1.4 is below the supported minimum 1.5"},
	} {
		t.Run(test.name, func(t *testing.T) {
			app, out, _ := testApp(t, "")
			require.NoError(t, app.writeDoctor(pgcue.DoctorReport{
				Connection: postgres.ConnectionInfo{ServerMajorVersion: 14, ReadOnly: true},
				Extensions: []pgcue.DoctorExtension{
					{
						Name:    "pg_stat_statements",
						Version: test.version,
						Minimum: "1.5",
						Checks:  []string{"statements.top"},
					},
				},
			}))
			require.Contains(t, out.String(), test.want)
		})
	}
}

func TestDoctorReadinessErrors(t *testing.T) {
	for _, test := range []struct {
		name, want, finding string
		version             int
		readOnly            bool
	}{
		{
			"unsupported server",
			"PostgreSQL 13 is unsupported; pgcue requires PostgreSQL 14 or later",
			"PostgreSQL 13 is unsupported; pgcue requires PostgreSQL 14 or later",
			13, true,
		},
		{"writable connection", "PostgreSQL connection is not read-only", "Session is not read-only", 14, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			app, out, _ := testApp(t, "")
			err := app.writeDoctor(pgcue.DoctorReport{
				Connection: postgres.ConnectionInfo{ServerMajorVersion: test.version, ReadOnly: test.readOnly},
			})
			require.EqualError(t, err, test.want)
			require.Contains(t, out.String(), test.finding)
		})
	}
}

func TestDoctorConnectionError(t *testing.T) {
	app, _, _ := testApp(t, "")
	err := app.Run(t.Context(), []string{"doctor", dsnFlag, invalidDSN})
	require.ErrorContains(t, err, "connect to PostgreSQL")
	require.NotNil(t, app.catalogue)
}

func TestDoctorPostgreSQL(t *testing.T) {
	app, out, stderr := testApp(t, "")
	args := []string{"doctor", dsnFlag, testutil.PostgresDSN(t)}
	require.Equal(t, ExitSuccess, Run(t.Context(), args, app.In, app.Out, app.Err), stderr.String())
	require.Empty(t, stderr.String())
	require.Contains(t, out.String(), "Server role: primary")
	require.Contains(t, out.String(), "Session is read-only")
}

func TestDoctorRefusedConnection(t *testing.T) {
	dsn, err := url.Parse(testutil.PostgresDSN(t))
	require.NoError(t, err)
	dsn.Host = net.JoinHostPort(dsn.Hostname(), "1")
	options := dsn.Query()
	options.Set("connect_timeout", "2")
	dsn.RawQuery = options.Encode()
	app, out, stderr := testApp(t, "")
	args := []string{"doctor", dsnFlag, dsn.String()}
	require.Equal(t, ExitFailure, Run(t.Context(), args, app.In, app.Out, app.Err))
	require.Empty(t, out.String())
	require.Contains(t, stderr.String(), "connect to PostgreSQL")
}
