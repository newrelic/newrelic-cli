//go:build unit

package aimdataset

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestDatasetCreateFromCsv(t *testing.T) {
	command := CmdDatasetCreateFromCsv

	assert.Equal(t, "create-from-csv", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"csv", "name"})
}
