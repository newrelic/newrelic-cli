//go:build unit

package federatedlogs

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestUpdatePartition(t *testing.T) {
	command := CmdUpdatePartition

	assert.Equal(t, "update-partition", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "id", "name"})
}
