//go:build unit

package datamanagement

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestDataManagementGetLimits(t *testing.T) {
	command := CmdDataManagementGetLimits

	assert.Equal(t, "get-limits", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId"})
}
