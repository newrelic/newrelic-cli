//go:build unit

package changeTracking

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateDeployment(t *testing.T) {
	command := CmdCreateDeployment

	assert.Equal(t, "create-deployment", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"validationFlags", "entityGuid", "version"})
}
