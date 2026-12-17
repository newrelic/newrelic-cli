//go:build unit

package logconfigurations

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateDataPartitionRule(t *testing.T) {
	command := CmdCreateDataPartitionRule

	assert.Equal(t, "create-data-partition-rule", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "enabled", "retentionPolicy", "targetDataPartition"})
}
