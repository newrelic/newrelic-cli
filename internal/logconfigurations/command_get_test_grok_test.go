//go:build unit

package logconfigurations

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestLogconfigurationsGetTestGrok(t *testing.T) {
	command := CmdLogconfigurationsGetTestGrok

	assert.Equal(t, "get-test-grok", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "grok"})
}
