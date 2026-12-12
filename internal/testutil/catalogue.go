package testutil

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bolajiwahab/pgcue/internal/catalogue"
)

// ExampleCatalogue keeps scripted menu and parameter tests independent of bundled
// catalogue ordering, with one topic and one check that requires a parameter.
func ExampleCatalogue(t *testing.T) *catalogue.Catalogue {
	t.Helper()
	catalog, err := catalogue.NewCatalogue([]catalogue.Topic{demoTopic()}, []catalogue.Check{
		{
			ID:          "demo.example",
			TopicID:     "demo",
			Name:        "Example",
			Description: "Demonstrates dynamic routing.",
			Result:      catalogue.CurrentResult,
			Guidance: catalogue.Guidance{
				UseWhen: []string{"Investigate database activity."},
				Inspect: []string{"Review the diagnostic result."},
			},
			Columns: []catalogue.Column{{Name: "value", Description: "Diagnostic result value."}},
			SQL: []catalogue.SQLVariant{{
				Requires: map[string]catalogue.Version{"postgresql": "14"}, Statement: "SELECT @name::text",
			}},
			Parameters: map[string]catalogue.Parameter{"name": {Type: catalogue.StringParameter, Required: true}},
		},
	}, nil)
	require.NoError(t, err)
	return catalog
}

// InvestigationCatalogue contains a one-step investigation and its check.
func InvestigationCatalogue(t *testing.T) *catalogue.Catalogue {
	t.Helper()
	check := catalogue.Check{
		ID:          "demo.example",
		TopicID:     "demo",
		Name:        "Example",
		Description: "Demonstrates slow request checks.",
		Guidance: catalogue.Guidance{
			UseWhen: []string{"Application requests are slow."}, Inspect: []string{"Long durations."},
		},
		Columns: []catalogue.Column{{Name: "value", Description: "Demonstration result."}},
		Result:  catalogue.CurrentResult,
		SQL: []catalogue.SQLVariant{
			{Requires: map[string]catalogue.Version{"postgresql": "14"}, Statement: "SELECT 1"},
		},
	}
	investigation := catalogue.Investigation{
		Topics: []string{
			"demo",
		},
		ID:          "slow-requests",
		Name:        "Slow requests",
		Description: "Investigate application latency.",
		Steps:       []catalogue.InvestigationStep{{Check: check.ID, Reason: "Find slow database work."}},
	}
	catalog, err := catalogue.NewCatalogue(
		[]catalogue.Topic{demoTopic()},
		[]catalogue.Check{check},
		[]catalogue.Investigation{investigation},
	)
	require.NoError(t, err)
	return catalog
}

func demoTopic() catalogue.Topic {
	return catalogue.Topic{
		ID: "demo", Name: "Demo", Description: "Test topic.", Overview: "Test overview.",
		KeyConcepts: []string{"Test concept."},
	}
}
