//go:build unit

package install

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateInstallStatus(t *testing.T) {
	command := CmdCreateInstallStatus

	assert.Equal(t, "create-install-status", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "cliVersion", "hostName", "installId", "installLibraryVersion", "kernelArch", "kernelVersion", "logFilePath", "os", "platform", "platformFamily", "platformVersion", "redirectUrl", "state"})
}
