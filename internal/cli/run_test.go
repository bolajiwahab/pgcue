package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bolajiwahab/pgcue/internal/catalogue"
	"github.com/bolajiwahab/pgcue/internal/output"
	"github.com/bolajiwahab/pgcue/internal/testutil"
)

const slowCheckSQL = "SELECT pg_sleep(10) AS value"

func outcomesCatalogue(t *testing.T) *catalogue.Catalogue {
	t.Helper()
	check := func(name, statement string, requires map[string]catalogue.Version) catalogue.Check {
		requires[catalogue.PostgreSQLDependency] = "14"
		return catalogue.Check{
			ID: "demo." + name, TopicID: "demo", Name: name, Description: "Test check.",
			Result:   catalogue.CurrentResult,
			Guidance: catalogue.Guidance{UseWhen: []string{"Testing."}, Inspect: []string{"The value."}},
			Columns:  []catalogue.Column{{Name: "value", Description: "Test value."}},
			SQL:      []catalogue.SQLVariant{{Requires: requires, Statement: statement}},
		}
	}
	investigation := func(id string, checks ...string) catalogue.Investigation {
		steps := make([]catalogue.InvestigationStep, len(checks))
		for i, check := range checks {
			steps[i] = catalogue.InvestigationStep{Check: check, Reason: "Testing."}
		}
		return catalogue.Investigation{
			ID: id, Name: id, Description: "Test investigation.", Topics: []string{"demo"}, Steps: steps,
		}
	}
	catalog, err := catalogue.NewCatalogue(
		[]catalogue.Topic{{
			ID: "demo", Name: "Demo", Description: "Test topic.", Overview: "Test overview.",
			KeyConcepts: []string{"Test concept."},
		}},
		[]catalogue.Check{
			check("succeeds", "SELECT 1 AS value", map[string]catalogue.Version{}),
			check("empty", "SELECT 1 AS value WHERE false", map[string]catalogue.Version{}),
			// The test database leaves pg_buffercache uninstalled, so this check is unavailable.
			check("unavailable", "SELECT 1 AS value", map[string]catalogue.Version{"pg_buffercache": "1.3"}),
			check("fails", "SELECT 1/0 AS value", map[string]catalogue.Version{}),
			check("slow", slowCheckSQL, map[string]catalogue.Version{}),
		},
		[]catalogue.Investigation{
			investigation("demo-outcomes", "demo.unavailable", "demo.fails", "demo.succeeds"),
			investigation("demo-slow", "demo.slow"),
		},
	)
	require.NoError(t, err)
	return catalog
}

func TestRunConnectionsPostgreSQL(t *testing.T) {
	app, out, stderr := testApp(t, "")
	args := []string{
		"run", "activity.connections", dsnFlag, testutil.PostgresDSN(t),
		"--limit", "NULL", outputFlag, "json",
	}
	require.Equal(t, ExitSuccess, Run(t.Context(), args, app.In, app.Out, app.Err), stderr.String())
	require.Empty(t, stderr.String())
	var document struct {
		Rows []struct {
			Application string `json:"application_name"`
			Connections int64  `json:"connections"`
			Active      int64  `json:"active"`
		} `json:"rows"`
	}
	require.NoError(t, json.Unmarshal(out.Bytes(), &document))
	var foundClient bool
	for _, row := range document.Rows {
		require.Positive(t, row.Connections)
		if row.Application == programName {
			require.Positive(t, row.Active)
			require.GreaterOrEqual(t, row.Connections, row.Active)
			foundClient = true
		}
	}
	require.True(t, foundClient, "results must include the CLI connection")
}

func TestRunEmptyResultPostgreSQL(t *testing.T) {
	app, out, stderr := testApp(t, "")
	app.catalogue = outcomesCatalogue(t)
	args := []string{"run", "demo.empty", dsnFlag, testutil.PostgresDSN(t), outputFlag, "json"}
	require.NoError(t, app.Run(t.Context(), args))
	require.Empty(t, stderr.String())

	var document struct {
		Status  string            `json:"status"`
		Columns []string          `json:"columns"`
		Rows    []json.RawMessage `json:"rows"`
	}
	require.NoError(t, json.Unmarshal(out.Bytes(), &document))
	require.Equal(t, output.Succeeded, document.Status)
	require.Equal(t, []string{"value"}, document.Columns)
	require.Equal(t, []json.RawMessage{}, document.Rows)
}

func TestRunMonitoringWarningsPostgreSQL(t *testing.T) {
	dsn, err := url.Parse(testutil.PostgresDSN(t))
	require.NoError(t, err)
	dsn.User = url.User("pgcue_reader")
	for _, id := range []string{"activity.connections", "statements.top"} {
		t.Run(id, func(t *testing.T) {
			app, out, stderr := testApp(t, "")
			args := []string{"run", id, dsnFlag, dsn.String(), outputFlag, "json"}
			require.Equal(t, ExitSuccess, Run(t.Context(), args, app.In, app.Out, app.Err), stderr.String())
			require.Contains(t, stderr.String(), "Results may be incomplete")
			var document struct {
				Rows []json.RawMessage `json:"rows"`
			}
			require.NoError(t, json.Unmarshal(out.Bytes(), &document))
			require.NotNil(t, document.Rows, "results must include rows")
		})
	}
}

type watchOutput struct {
	documents int
	cancel    context.CancelFunc
}

func (w *watchOutput) Write(p []byte) (int, error) {
	w.documents += bytes.Count(p, []byte("\n"))
	if w.documents >= 2 {
		w.cancel()
	}
	return len(p), nil
}

func TestRunWatchRepeatsUntilInterrupted(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	app, _, stderr := testApp(t, "")
	out := &watchOutput{cancel: cancel}
	args := []string{
		"run", "activity.connections", dsnFlag, testutil.PostgresDSN(t),
		watchFlag, "10ms", outputFlag, "json",
	}
	require.Equal(t, ExitInterrupted, Run(ctx, args, app.In, out, app.Err), stderr.String())
	require.Empty(t, stderr.String())
	require.Equal(t, 2, out.documents)
}

func TestRunWatchStopsAfterCountPostgreSQL(t *testing.T) {
	app, out, stderr := testApp(t, "")
	app.catalogue = outcomesCatalogue(t)
	args := []string{
		"run", "demo.succeeds", dsnFlag, testutil.PostgresDSN(t), outputFlag, "json", watchFlag, "1ms", countFlag, "2",
	}
	require.NoError(t, app.Run(t.Context(), args))
	require.Empty(t, stderr.String())
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	require.Len(t, lines, 2)
	for _, line := range lines {
		var document struct {
			Check  string           `json:"check"`
			Status string           `json:"status"`
			Rows   []map[string]int `json:"rows"`
		}
		require.NoError(t, json.Unmarshal([]byte(line), &document))
		require.Equal(t, "demo.succeeds", document.Check)
		require.Equal(t, output.Succeeded, document.Status)
		require.Equal(t, []map[string]int{{"value": 1}}, document.Rows)
	}
}

func TestRunWatchReportsFailedRuns(t *testing.T) {
	for _, test := range []struct {
		count int
		want  string
	}{
		{1, "1 of 1 run failed"},
		{3, "3 of 3 runs failed"},
	} {
		t.Run(test.want, func(t *testing.T) {
			app, _, stderr := testApp(t, "")
			args := []string{
				"run", "activity.connections", dsnFlag, invalidDSN,
				watchFlag, "1ms", countFlag, strconv.Itoa(test.count),
			}
			require.EqualError(t, app.Run(t.Context(), args), test.want)
			require.Equal(t, test.count, strings.Count(stderr.String(), "error: connect to PostgreSQL"))
		})
	}
}

func TestRunInvestigationPostgreSQL(t *testing.T) {
	dsn := testutil.PostgresDSN(t)
	const want = "investigation completed with 1 failed check"

	t.Run("table", func(t *testing.T) {
		app, out, stderr := testApp(t, "")
		app.catalogue = outcomesCatalogue(t)
		require.EqualError(t, app.Run(t.Context(), []string{"run", "demo-outcomes", dsnFlag, dsn}), want)
		require.Contains(t, out.String(), "Check: demo.succeeds")
		require.Contains(t, stderr.String(), `warning: check "demo.unavailable"`)
		require.Contains(t, stderr.String(), "division by zero")
	})

	t.Run("json", func(t *testing.T) {
		app, out, stderr := testApp(t, "")
		app.catalogue = outcomesCatalogue(t)
		args := []string{"run", "demo-outcomes", dsnFlag, dsn, outputFlag, "json"}
		require.EqualError(t, app.Run(t.Context(), args), want)
		require.Empty(t, stderr.String(), "JSON output reports each step's problem in the document")
		var document struct {
			Investigation string `json:"investigation"`
			Results       []struct {
				Check  string           `json:"check"`
				Status string           `json:"status"`
				Rows   []map[string]any `json:"rows"`
				Error  string           `json:"error"`
			} `json:"results"`
		}
		require.NoError(t, json.Unmarshal(out.Bytes(), &document))
		require.Equal(t, "demo-outcomes", document.Investigation)
		statuses := make([][2]string, len(document.Results))
		for i, result := range document.Results {
			statuses[i] = [2]string{result.Check, result.Status}
		}
		require.Equal(t, [][2]string{
			{"demo.unavailable", output.Unavailable},
			{"demo.fails", output.Failed},
			{"demo.succeeds", output.Succeeded},
		}, statuses)
		require.Contains(t, document.Results[0].Error, "pg_buffercache: not installed")
		require.Contains(t, document.Results[1].Error, "division by zero")
		require.Equal(t, []map[string]any{{"value": float64(1)}}, document.Results[2].Rows)
	})
}

func TestRunInvestigationConnectionFailure(t *testing.T) {
	args := []string{"run", "connection-exhaustion", dsnFlag, invalidDSN}

	t.Run("table", func(t *testing.T) {
		app, out, _ := testApp(t, "")
		require.ErrorContains(t, app.Run(t.Context(), args), "connect to PostgreSQL")
		require.Empty(t, out.String(), "no step runs without a connection")
	})

	t.Run("json", func(t *testing.T) {
		app, out, _ := testApp(t, "")
		err := app.Run(t.Context(), slices.Concat(args, []string{outputFlag, "json"}))
		require.ErrorContains(t, err, "connect to PostgreSQL")
		var document map[string]any
		require.NoError(t, json.Unmarshal(out.Bytes(), &document))
		require.Equal(t, "connection-exhaustion", document["investigation"])
		require.Equal(t, err.Error(), document["error"])
		require.NotContains(t, document, "results")
	})
}

func TestRunInterruptedDuringQueryReportsNothing(t *testing.T) {
	dsn := testutil.PostgresDSN(t)
	observer := testutil.ConnectPostgres(t)
	for _, args := range [][]string{
		{"run", "demo.slow", outputFlag, "json"},
		{"run", "demo.slow", watchFlag, "1s"},
		{"run", "demo-slow", outputFlag, "json"},
	} {
		t.Run(strings.Join(args[1:], " "), func(t *testing.T) {
			app, out, stderr := testApp(t, "")
			app.catalogue = outcomesCatalogue(t)
			ctx, cancel := context.WithCancel(t.Context())
			done := make(chan struct{})
			var runErr error
			go func() {
				defer close(done)
				runErr = app.Run(ctx, slices.Concat(args, []string{dsnFlag, dsn}))
			}()
			defer func() {
				cancel()
				<-done
			}()

			require.EventuallyWithT(t, func(collect *assert.CollectT) {
				var running bool
				err := observer.QueryRow(ctx, `
					SELECT EXISTS (
						SELECT FROM pg_catalog.pg_stat_activity
						WHERE state = 'active' AND query = $1
					)`, slowCheckSQL).Scan(&running)
				require.NoError(collect, err)
				require.True(collect, running, "the check query must start before cancellation")
			}, 5*time.Second, 10*time.Millisecond)
			cancel()
			<-done

			require.ErrorIs(t, runErr, context.Canceled)
			require.Empty(t, out.String(), "an interrupted run writes no result")
			require.Empty(t, stderr.String(), "an interrupted run is not reported as failed")
		})
	}
}
