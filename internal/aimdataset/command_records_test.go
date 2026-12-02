//go:build unit

package aimdataset

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestUpsertRecords(t *testing.T) {
	command := CmdUpsertRecords

	assert.Equal(t, "upsert-records", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"datasetId", "deleteRecordIds"})
}
