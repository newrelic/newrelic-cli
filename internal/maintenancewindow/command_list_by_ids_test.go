//go:build unit

package maintenancewindow

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestMaintenanceWindowListByIds(t *testing.T) {
	command := CmdMaintenanceWindowListByIds

	assert.Equal(t, "list-by-ids", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{})
}
