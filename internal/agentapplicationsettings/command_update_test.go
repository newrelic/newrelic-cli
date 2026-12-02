//go:build unit

package agentapplicationsettings

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestSettingsUpdate(t *testing.T) {
	command := CmdSettingsUpdate

	assert.Equal(t, "update", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"guid"})
}
