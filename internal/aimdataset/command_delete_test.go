//go:build unit

package aimdataset

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestAIMonitoringDelete(t *testing.T) {
	command := CmdAIMonitoringDelete

	assert.Equal(t, "delete", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"datasetId"})
}
