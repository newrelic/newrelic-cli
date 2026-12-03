//go:build unit

package synthetics

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateScriptAPIMonitor(t *testing.T) {
	command := CmdCreateScriptAPIMonitor

	assert.Equal(t, "create-script-api-monitor", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"name", "period", "status", "script"})
}
