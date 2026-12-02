//go:build unit

package maintenancewindow

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestMaintenanceWindowListByAffectedEntityId(t *testing.T) {
	command := CmdMaintenanceWindowListByAffectedEntityId

	assert.Equal(t, "list-by-affected-entity-id", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"affectedEntityId"})
}
