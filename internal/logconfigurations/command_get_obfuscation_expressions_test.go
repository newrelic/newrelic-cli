//go:build unit

package logconfigurations

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestLogconfigurationsGetObfuscationExpressions(t *testing.T) {
	command := CmdLogconfigurationsGetObfuscationExpressions

	assert.Equal(t, "get-obfuscation-expressions", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId"})
}
