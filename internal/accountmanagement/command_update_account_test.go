//go:build unit

package accountmanagement

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestAccountManagementUpdateAccount(t *testing.T) {
	command := CmdAccountManagementUpdateAccount

	assert.Equal(t, "update-account", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"id", "name"})
}
