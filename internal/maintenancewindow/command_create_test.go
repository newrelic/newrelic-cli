//go:build unit

package maintenancewindow

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestMaintenanceWindowCreate(t *testing.T) {
	command := CmdMaintenanceWindowCreate

	assert.Equal(t, "create", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"affectedEntityType", "duration", "name", "startTime", "timezone"})
}
