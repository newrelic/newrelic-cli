//go:build unit

package fleetcontrol

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateFleetDeployment(t *testing.T) {
	command := CmdCreateFleetDeployment

	assert.Equal(t, "create-fleet-deployment", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"fleetId"})
}
