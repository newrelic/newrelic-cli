//go:build unit

package synthetics

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateMonthlyMonitorDowntime(t *testing.T) {
	command := CmdCreateMonthlyMonitorDowntime

	assert.Equal(t, "create-monthly-monitor-downtime", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "endTime", "name", "startTime", "timezone"})
}
