//go:build unit

package maintenancewindow

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestMaintenanceWindowUpcomingOccurrences(t *testing.T) {
	command := CmdMaintenanceWindowUpcomingOccurrences

	assert.Equal(t, "upcoming-occurrences", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"id"})
}
