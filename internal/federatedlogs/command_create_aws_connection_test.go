//go:build unit

package federatedlogs

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreateAwsConnection(t *testing.T) {
	command := CmdCreateAwsConnection

	assert.Equal(t, "create-aws-connection", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"name"})
}
