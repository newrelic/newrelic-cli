//go:build unit

package synthetics

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateWeeklyMonitorDowntime(t *testing.T) {
	command := CmdCreateWeeklyMonitorDowntime

	assert.Equal(t, "create-weekly-monitor-downtime", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "endTime", "maintenanceDays", "name", "startTime", "timezone"})
}
