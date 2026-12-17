//go:build unit

package logconfigurations

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestLogconfigurationsCreateObfuscationExpression(t *testing.T) {
	command := CmdLogconfigurationsCreateObfuscationExpression

	assert.Equal(t, "create-obfuscation-expression", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "name", "regex"})
}
