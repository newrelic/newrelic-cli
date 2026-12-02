//go:build unit

package agentapplication

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateBrowser(t *testing.T) {
	command := CmdCreateBrowser

	assert.Equal(t, "create-browser", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "name"})
}
