//go:build unit

package accountmanagement

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestGetManagedAccounts(t *testing.T) {
	command := CmdGetManagedAccounts

	assert.Equal(t, "get-managed-accounts", command.Name())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{})
}
