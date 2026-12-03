//go:build unit

package logconfigurations

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateParsingRule(t *testing.T) {
	command := CmdCreateParsingRule

	assert.Equal(t, "create-parsing-rule", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "description", "enabled", "grok", "lucene", "nrql"})
}
