//go:build unit

package aimdataset

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestAIMonitoringGetRecords(t *testing.T) {
	command := CmdAIMonitoringGetRecords

	assert.Equal(t, "get-records", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "aimDatasetId", "cursor", "versionId"})
}
