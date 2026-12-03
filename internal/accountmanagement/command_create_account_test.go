//go:build unit

package accountmanagement

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestAccountManagementCreateAccount(t *testing.T) {
	command := CmdAccountManagementCreateAccount

	assert.Equal(t, "create-account", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"name"})
}
