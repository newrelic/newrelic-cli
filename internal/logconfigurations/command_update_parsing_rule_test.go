//go:build unit

package logconfigurations

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestUpdateParsingRule(t *testing.T) {
	command := CmdUpdateParsingRule

	assert.Equal(t, "update-parsing-rule", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "id", "description", "enabled", "grok", "lucene", "nrql"})
}
