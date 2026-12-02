//go:build unit

package ainotifications

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestUpdateDestination(t *testing.T) {
	command := CmdUpdateDestination

	assert.Equal(t, "update-destination", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "destinationId", "name", "type", "scopeId", "scopeType"})
}
