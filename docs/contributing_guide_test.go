package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bolajiwahab/pgcue/knowledge"
)

var yamlBlock = regexp.MustCompile("(?s)```yaml\n(.*?)```")

// TestContributorGuideExample keeps the guide's example check honest. It is the bundled
// activity.idle_transactions check verbatim, so the guide cannot teach a stale column
// order: the integration test runs that check on every supported PostgreSQL version and
// asserts its declared columns match the order PostgreSQL returns.
func TestContributorGuideExample(t *testing.T) {
	guide, err := os.ReadFile(filepath.Join("docs", "contributing.md"))
	require.NoError(t, err)

	var example string
	for _, block := range yamlBlock.FindAllStringSubmatch(string(guide), -1) {
		if strings.HasPrefix(block[1], "---\n") {
			example = block[1]
		}
	}
	require.NotEmpty(t, example, "the guide must show a complete check example")

	bundled, err := knowledge.FS.ReadFile("topics/activity/checks/idle_transactions.yaml")
	require.NoError(t, err)
	require.Equal(t, string(bundled), example,
		"the guide's example must stay identical to the check it tells contributors to copy")
}
