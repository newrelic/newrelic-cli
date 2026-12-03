//go:build unit

package synthetics

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateOnceMonitorDowntime(t *testing.T) {
	command := CmdCreateOnceMonitorDowntime

	assert.Equal(t, "create-once-monitor-downtime", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"name", "startTime", "endTime", "timezone"})
}
