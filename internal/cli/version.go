package cli

import (
	"context"
	"fmt"
	"runtime"
)

// version is updated by make release.
const version = "0.1.0"

func (app *App) printVersion(context.Context, []string, []string) error {
	_, err := fmt.Fprintf(
		app.Out,
		"%s %s, Compiler: %s %s\n",
		programName,
		version,
		runtime.Compiler,
		runtime.Version(),
	)
	return err
}
