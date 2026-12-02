//go:build unit

package cloud

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCloudGetLinkedAccounts(t *testing.T) {
	command := CmdCloudGetLinkedAccounts

	assert.Equal(t, "get-linked-accounts", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"provider"})
}
