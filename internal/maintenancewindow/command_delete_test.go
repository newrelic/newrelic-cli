//go:build unit

package maintenancewindow

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestMaintenanceWindowDelete(t *testing.T) {
	command := CmdMaintenanceWindowDelete

	assert.Equal(t, "delete", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"id"})
}
