//go:build unit

package federatedlogs

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestUpdateAwsConnection(t *testing.T) {
	command := CmdUpdateAwsConnection

	assert.Equal(t, "update-aws-connection", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"id", "version", "name"})
}
