//go:build unit

package federatedlogs

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestFederatedlogsGetSetup(t *testing.T) {
	command := CmdFederatedlogsGetSetup

	assert.Equal(t, "get-setup", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "id"})
}
