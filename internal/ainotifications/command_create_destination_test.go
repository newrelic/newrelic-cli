//go:build unit

package ainotifications

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateDestination(t *testing.T) {
	command := CmdCreateDestination

	assert.Equal(t, "create-destination", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "name", "type"})
}
