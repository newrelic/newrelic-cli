//go:build unit

package agentapplication

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestEnableApmBrowser(t *testing.T) {
	command := CmdEnableApmBrowser

	assert.Equal(t, "enable-apm-browser", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"guid"})
}
