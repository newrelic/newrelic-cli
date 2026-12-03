//go:build unit

package ainotifications

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateChannel(t *testing.T) {
	command := CmdCreateChannel

	assert.Equal(t, "create-channel", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "destinationId", "name", "product", "type"})
}
