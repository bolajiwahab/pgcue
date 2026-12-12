package manual

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bolajiwahab/pgcue/internal/catalogue"
	"github.com/bolajiwahab/pgcue/internal/output"
)

func testCheck() catalogue.Check {
	minimum := int64(1)
	return catalogue.Check{
		ID:          "activity.connections",
		TopicID:     "activity",
		Name:        "Connections",
		Description: "Inspect sessions.",
		Result:      catalogue.CurrentResult,
		Guidance: catalogue.Guidance{
			UseWhen: []string{"Requests are slow."},
			Inspect: []string{"Connection counts."},
			Related: []string{"activity.waits"},
		},
		Columns: []catalogue.Column{
			{Name: "database_name", Description: "Database the sessions belong to."},
			{Name: "connections", Description: "Session count."},
		},
		Parameters: map[string]catalogue.Parameter{
			"database_name": {
				Type: catalogue.StringParameter, Required: true, Description: "Database to inspect.",
			},
			"limit": {
				Type: catalogue.IntegerParameter, Default: int64(20), Minimum: &minimum,
				Description: "Maximum rows.",
			},
		},
		SQL: []catalogue.SQLVariant{{
			Requires:  map[string]catalogue.Version{catalogue.PostgreSQLDependency: "14"},
			Statement: "SELECT @database_name AS database_name, 1 AS connections LIMIT @limit",
		}},
	}
}

func TestCheckManual(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, Check(&out, output.Style{}, testCheck()))
	require.Equal(t, `Connections

Inspect sessions.

Identifier:
  activity.connections

Run:
  pgcue run activity.connections --database-name <database-name>

Result semantics:
  Current state at execution time.

Use when:
  - Requests are slow.

Inspect:
  - Connection counts.

Result columns:
  database_name: Database the sessions belong to.
  connections: Session count.

Related checks:
  - activity.waits

Compatibility:
  - PostgreSQL 14+

Parameters:
  database_name
    Type:        string
    Required:    yes
    Description: Database to inspect.
  limit
    Type:        integer
    Required:    no
    Default:     20
    Minimum:     1
    Description: Maximum rows.
`, out.String())
}

func TestCheckManualWithoutRelatedOrParameters(t *testing.T) {
	check := testCheck()
	check.Guidance.Related = nil
	check.Parameters = nil
	check.Result = catalogue.SnapshotResult

	var out bytes.Buffer
	require.NoError(t, Check(&out, output.Style{}, check))
	require.NotContains(t, out.String(), "Related checks:")
	require.Contains(t, out.String(), `Run:
  pgcue run activity.connections

Result semantics:
  Point-in-time measurement at execution time.
`)
	require.Contains(t, out.String(), `Parameters:
  None
`)
}

func TestSQLManual(t *testing.T) {
	check := testCheck()
	check.SQL = []catalogue.SQLVariant{
		{
			Requires:  map[string]catalogue.Version{catalogue.PostgreSQLDependency: "14"},
			Statement: "SELECT @database_name AS database_name, 1 AS connections LIMIT @limit",
		},
		{
			Requires: map[string]catalogue.Version{
				catalogue.PostgreSQLDependency: "16",
				"pg_stat_statements":           "1.9",
			},
			Statement: "SELECT @database_name AS database_name, 2 AS connections LIMIT @limit",
		},
	}

	var out bytes.Buffer
	require.NoError(t, SQL(&out, check))
	require.Equal(t, `-- PostgreSQL 14+
SELECT @database_name AS database_name, 1 AS connections LIMIT @limit
-- PostgreSQL 16+ with pg_stat_statements 1.9+
SELECT @database_name AS database_name, 2 AS connections LIMIT @limit`, out.String())
}

func testCatalogue(t *testing.T) (*catalogue.Catalogue, catalogue.Topic, catalogue.Investigation) {
	t.Helper()
	topic := catalogue.Topic{
		ID:          "activity",
		Name:        "Database activity",
		Description: "Sessions and transactions.",
		Overview:    "Each connection has a backend.",
		KeyConcepts: []string{"Idle transactions retain locks."},
	}
	check := testCheck()
	check.Guidance.Related = nil
	// An investigation step cannot supply arguments, so its check takes no required ones.
	check.Parameters = map[string]catalogue.Parameter{
		"database_name": {Type: catalogue.StringParameter, Description: "Database to inspect."},
		"limit":         {Type: catalogue.IntegerParameter, Default: int64(20), Description: "Maximum rows."},
	}
	investigation := catalogue.Investigation{
		ID:          "connection-exhaustion",
		Name:        "Connection exhaustion",
		Description: "Find what is holding connections.",
		Topics:      []string{topic.ID},
		Steps: []catalogue.InvestigationStep{
			{Check: check.ID, Reason: "Count sessions per database."},
		},
	}
	catalog, err := catalogue.NewCatalogue(
		[]catalogue.Topic{topic},
		[]catalogue.Check{check},
		[]catalogue.Investigation{investigation},
	)
	require.NoError(t, err)
	return catalog, topic, investigation
}

func TestTopicManual(t *testing.T) {
	catalog, topic, _ := testCatalogue(t)

	var out bytes.Buffer
	require.NoError(t, Topic(&out, output.Style{}, catalog, topic))
	require.Equal(t, `
Database activity

Sessions and transactions.

Each connection has a backend.

Key concepts:
  - Idle transactions retain locks.

Investigations:
  Connection exhaustion (connection-exhaustion)
    Run: pgcue investigate connection-exhaustion


Related checks:
  activity.connections  Connections
    Describe: pgcue describe activity.connections

`, out.String())
}

func TestInvestigationManual(t *testing.T) {
	catalog, _, investigation := testCatalogue(t)

	var out bytes.Buffer
	require.NoError(t, Investigation(&out, output.Style{}, catalog, investigation))
	require.Equal(t, `Connection exhaustion

Find what is holding connections.

1. Connections
   Check: activity.connections
   Count sessions per database.
   Run: pgcue run activity.connections

Run the complete investigation:
  pgcue investigate connection-exhaustion
`, out.String())
}

func TestManualStyling(t *testing.T) {
	var plain, styled bytes.Buffer
	require.NoError(t, Check(&plain, output.Style{}, testCheck()))
	require.NoError(t, Check(&styled, output.Style{Enabled: true}, testCheck()))

	require.NotContains(t, plain.String(), "\x1b[")
	require.Contains(t, styled.String(), (output.Style{Enabled: true}).Heading("Connections"))
	require.Contains(t, styled.String(), (output.Style{Enabled: true}).Cyan("activity.connections"))
}

func TestBullets(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, Bullets(&out, "Use when:", []string{"First.", "Second."}))
	require.Equal(t, "\nUse when:\n  - First.\n  - Second.\n", out.String())
}
