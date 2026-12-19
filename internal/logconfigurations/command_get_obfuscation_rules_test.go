//go:build unit

package logconfigurations

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestLogconfigurationsGetObfuscationRules(t *testing.T) {
	command := CmdLogconfigurationsGetObfuscationRules

	assert.Equal(t, "get-obfuscation-rules", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId"})
}
