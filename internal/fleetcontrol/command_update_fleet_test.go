//go:build unit

package fleetcontrol

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestFleetUpdate(t *testing.T) {
	command := CmdFleetUpdate

	assert.Equal(t, "fleet-update", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"id"})
}
