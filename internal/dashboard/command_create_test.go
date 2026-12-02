//go:build unit

package dashboard

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestDashboardCreate(t *testing.T) {
	command := CmdDashboardCreate

	assert.Equal(t, "create", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "name", "permissions"})
}
