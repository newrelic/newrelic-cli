//go:build unit

package synthetics

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateDailyMonitorDowntime(t *testing.T) {
	command := CmdCreateDailyMonitorDowntime

	assert.Equal(t, "create-daily-monitor-downtime", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"name", "startTime", "endTime", "timezone"})
}
