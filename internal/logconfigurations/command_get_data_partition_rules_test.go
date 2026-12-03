//go:build unit

package logconfigurations

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestLogconfigurationsGetDataPartitionRules(t *testing.T) {
	command := CmdLogconfigurationsGetDataPartitionRules

	assert.Equal(t, "get-data-partition-rules", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId"})
}
