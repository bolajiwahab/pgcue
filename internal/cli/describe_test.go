package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bolajiwahab/pgcue/internal/manual"
	"github.com/bolajiwahab/pgcue/internal/output"
)

func TestDescribeRendersCheck(t *testing.T) {
	app, out, _ := testApp(t, "")
	require.NoError(t, app.Run(t.Context(), []string{"describe", "storage.index_size"}))

	check, ok := app.catalogue.GetCheck("storage.index_size")
	require.True(t, ok)
	var want bytes.Buffer
	require.NoError(t, manual.Check(&want, app.Style, check))
	require.Equal(t, want.String(), out.String())
	require.Contains(t, out.String(), "pgcue run storage.index_size --schema <schema> --index <index>\n")
}

func TestDescribeRendersInvestigation(t *testing.T) {
	app, out, _ := testApp(t, "")
	require.NoError(t, app.Run(t.Context(), []string{"describe", "connection-exhaustion"}))

	investigation, ok := app.catalogue.GetInvestigation("connection-exhaustion")
	require.True(t, ok)
	var want bytes.Buffer
	require.NoError(t, manual.Investigation(&want, app.Style, app.catalogue, investigation))
	require.Equal(t, want.String(), out.String())
}

func TestTopicRendersTopic(t *testing.T) {
	for _, command := range []string{"describe", "topic"} {
		t.Run(command, func(t *testing.T) {
			app, out, _ := testApp(t, "")
			require.NoError(t, app.Run(t.Context(), []string{command, "wal"}))

			topic, ok := app.catalogue.GetTopic("wal")
			require.True(t, ok)
			var want bytes.Buffer
			require.NoError(t, manual.Topic(&want, app.Style, app.catalogue, topic))
			require.Equal(t, want.String(), out.String())
		})
	}
}

func TestSQLRendersUnstyledStatements(t *testing.T) {
	app, out, _ := testApp(t, "")
	app.Style = output.Style{Enabled: true}
	require.NoError(t, app.Run(t.Context(), []string{"sql", "statements.top"}))

	check, ok := app.catalogue.GetCheck("statements.top")
	require.True(t, ok)
	var want bytes.Buffer
	require.NoError(t, manual.SQL(&want, check))
	require.Equal(t, want.String(), out.String())
	require.NotContains(t, out.String(), "\x1b[")
}

func TestUnknownDocument(t *testing.T) {
	for _, test := range []struct{ command, id, want string }{
		{"describe", "missing", `unknown check, topic, or investigation "missing"`},
		{"sql", "missing", `unknown check "missing"`},
		{"topic", "wla", `unknown topic "wla"; did you mean "wal"?`},
	} {
		t.Run(test.command, func(t *testing.T) {
			app, out, _ := testApp(t, "")
			err := app.Run(t.Context(), []string{test.command, test.id})
			require.ErrorContains(t, err, test.want)
			var exitError *ExitError
			require.ErrorAs(t, err, &exitError)
			require.Equal(t, ExitInvalidInput, exitError.Code)
			require.Empty(t, out.String())
		})
	}
}
