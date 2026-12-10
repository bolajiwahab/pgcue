package cli

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompletionScripts(t *testing.T) {
	for _, test := range []struct {
		shell, registration, arguments string
	}{
		{"bash", "complete -F _pgcue_complete pgcue", `"${COMP_WORDS[@]:1}"`},
		{"fish", "complete -c pgcue", `"$current"`},
		{"zsh", "compdef _pgcue pgcue", `"${words[@]:1}"`},
	} {
		t.Run(test.shell, func(t *testing.T) {
			app, out, _ := testApp(t, "")
			require.NoError(t, app.Run(t.Context(), []string{"completion", test.shell}))
			require.Contains(t, out.String(), "__complete")
			require.Contains(t, out.String(), test.registration)
			require.Contains(t, out.String(), test.arguments)
		})
	}
}

func TestCompletionCandidates(t *testing.T) {
	app, out, _ := testApp(t, "")
	require.NoError(t, app.Run(t.Context(), []string{"__complete"}))
	require.Contains(t, strings.Fields(out.String()), "run")

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"r"}, "run\n"},
		{[]string{"run", "storage.table_s"}, "storage.table_size\n"},
		{[]string{"sql", "storage.table_s"}, "storage.table_size\n"},
		{[]string{"describe", "statements"}, "statements\nstatements.top\n"},
		{[]string{"topic", "sto"}, "storage\n"},
		{[]string{"investigate", "connection"}, "connection-exhaustion\n"},
		{[]string{"completion", ""}, "bash\nfish\nzsh\n"},
		{[]string{"investigate", "connection-exhaustion", "--d"}, dsnFlag + "\n"},
		{[]string{"list", "--"}, availableFlag + "\n"},
		{[]string{"list", availableFlag, "--"}, dsnFlag + "\n" + timeoutFlag + "\n"},
		{[]string{dsnFlag, "local", "--t"}, timeoutFlag + "\n"},
		{[]string{"run", "storage.table_size", "--s"}, "--schema\n"},
		{[]string{"run", "activity.idle_transactions", "--m"}, "--minimum-duration\n"},
		{[]string{"run", "activity.connections", outputFlag, "j"}, "json\n"},
		{[]string{"run", "connection-exhaustion", outputFlag + "=t"}, outputFlag + "=table\n"},
		{[]string{"run", "storage.table_size", "--schema=public", "--ta"}, "--table\n"},
		{[]string{"run", "storage.table_size", "--schema", "", "--ta"}, "--table\n"},
		{[]string{"doctor", dsnFlag, "local"}, ""},
		{[]string{"run", "storage.table_size", "extra", ""}, ""},
		{[]string{"unknown", ""}, ""},
		{[]string{outputFlag + "=j"}, ""},
		{[]string{"run", "missing.check", outputFlag + "=j"}, ""},
		{[]string{"investigate", "missing", outputFlag + "=j"}, ""},
		{[]string{"run", "storage.table_size", "--unknown=x", ""}, ""},
		{[]string{"run", "storage.table_size", "--schema", outputFlag, "j"}, ""},
	} {
		t.Run(strings.Join(append([]string{"pgcue"}, test.args...), " "), func(t *testing.T) {
			app, out, _ := testApp(t, "")
			require.NoError(t, app.Run(t.Context(), append([]string{"__complete"}, test.args...)))
			require.Equal(t, test.want, out.String())
		})
	}
}

func TestCompletionErrors(t *testing.T) {
	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"completion"}, "usage: pgcue completion <bash|zsh|fish>"},
		{[]string{"completion", "powershell"}, `unsupported shell "powershell"; expected bash, zsh, or fish`},
	} {
		t.Run(strings.Join(test.args, " "), func(t *testing.T) {
			app, _, _ := testApp(t, "")
			err := app.Run(t.Context(), test.args)
			require.EqualError(t, err, test.want)
			var exitError *ExitError
			require.ErrorAs(t, err, &exitError)
			require.Equal(t, ExitInvalidInput, exitError.Code)
		})
	}
}
