//go:build unit

package logconfigurations

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateObfuscationRule(t *testing.T) {
	command := CmdCreateObfuscationRule

	assert.Equal(t, "create-obfuscation-rule", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "enabled", "filter", "name"})
}
