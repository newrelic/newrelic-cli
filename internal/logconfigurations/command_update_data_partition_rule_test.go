//go:build unit

package logconfigurations

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestUpdateDataPartitionRule(t *testing.T) {
	command := CmdUpdateDataPartitionRule

	assert.Equal(t, "update-data-partition-rule", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "id", "enabled", "retentionPolicy", "targetDataPartition"})
}
