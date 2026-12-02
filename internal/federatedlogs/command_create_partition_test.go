//go:build unit

package federatedlogs

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreatePartition(t *testing.T) {
	command := CmdCreatePartition

	assert.Equal(t, "create-partition", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "setupId", "name"})
}
