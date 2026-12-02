//go:build unit

package datamanagement

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestDataManagementCreateAccountLimit(t *testing.T) {
	command := CmdDataManagementCreateAccountLimit

	assert.Equal(t, "create-account-limit", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "overrideReason", "overrideValue"})
}
