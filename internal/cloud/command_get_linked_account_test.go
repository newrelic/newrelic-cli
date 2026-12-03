//go:build unit

package cloud

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCloudGetLinkedAccount(t *testing.T) {
	command := CmdCloudGetLinkedAccount

	assert.Equal(t, "get-linked-account", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "id"})
}
