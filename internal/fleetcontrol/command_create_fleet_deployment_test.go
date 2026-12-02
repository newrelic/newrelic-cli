//go:build unit

package fleetcontrol

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestFleetDeploymentCreate(t *testing.T) {
	command := CmdFleetDeploymentCreate

	assert.Equal(t, "create-deployment", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"fleet-id"})
}
