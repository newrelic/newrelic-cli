//go:build unit

package ainotifications

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestNotificationsDeleteDestination(t *testing.T) {
	command := CmdNotificationsDeleteDestination

	assert.Equal(t, "delete-destination", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "destinationId", "id", "type"})
}
