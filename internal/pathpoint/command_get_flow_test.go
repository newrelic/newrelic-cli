//go:build unit

package pathpoint

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestPathPointGetFlow(t *testing.T) {
	command := CmdPathPointGetFlow

	assert.Equal(t, "get-flow", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "guid"})
}
