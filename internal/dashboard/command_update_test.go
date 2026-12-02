//go:build unit

package dashboard

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestDashboardUpdate(t *testing.T) {
	command := CmdDashboardUpdate

	assert.Equal(t, "update", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"guid", "name", "permissions"})
}
