//go:build unit

package workflowautomation

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestWorkflowAutomationGetWorkflow(t *testing.T) {
	command := CmdWorkflowAutomationGetWorkflow

	assert.Equal(t, "get-workflow", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "name", "version"})
}
