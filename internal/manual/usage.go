package manual

import (
	"maps"
	"slices"
	"strings"

	"github.com/bolajiwahab/pgcue/internal/catalogue"
	"github.com/bolajiwahab/pgcue/internal/output"
)

// Program is the command name used in documented invocations.
const Program = "pgcue"

// FlagName converts a check parameter name to its CLI flag name, without dashes.
func FlagName(parameter string) string { return strings.ReplaceAll(parameter, "_", "-") }

// ParameterNames returns schema first, followed by the remaining parameters in alphabetical order.
func ParameterNames(parameters map[string]catalogue.Parameter) []string {
	names := slices.Sorted(maps.Keys(parameters))
	if index := slices.Index(names, "schema"); index > 0 {
		names = slices.Insert(slices.Delete(names, index, index+1), 0, "schema")
	}
	return names
}

// CheckCommand returns the command that runs a check with its required parameters.
func CheckCommand(style output.Style, check catalogue.Check) string {
	parts := []string{Program, "run", style.Cyan(check.ID)}
	for _, name := range ParameterNames(check.Parameters) {
		if check.Parameters[name].Required {
			flag := FlagName(name)
			parts = append(parts, "--"+flag, "<"+flag+">")
		}
	}
	return strings.Join(parts, " ")
}
