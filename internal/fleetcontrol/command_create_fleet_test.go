//go:build unit

package fleetcontrol

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestFleetCreate(t *testing.T) {
	command := CmdFleetCreate

	assert.Equal(t, "create-fleet", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"name", "managed-entity-type"})
}
