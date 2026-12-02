//go:build unit

package install

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateRecipeEvent(t *testing.T) {
	command := CmdCreateRecipeEvent

	assert.Equal(t, "create-recipe-event", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "cliVersion", "complete", "displayName", "entityGuid", "hostName", "kernelArch", "kernelVersion", "logFilePath", "name", "os", "platform", "platformFamily", "platformVersion", "status", "targetedInstall", "timestamp", "validationDurationMilliseconds"})
}
