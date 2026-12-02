//go:build unit

package aimdataset

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestAIMonitoringDeleteVersion(t *testing.T) {
	command := CmdAIMonitoringDeleteVersion

	assert.Equal(t, "delete-version", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"datasetId", "versionId"})
}
