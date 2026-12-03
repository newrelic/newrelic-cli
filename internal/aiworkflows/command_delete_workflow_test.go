//go:build unit

package aiworkflows

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestWorkflowsDeleteWorkflow(t *testing.T) {
	command := CmdWorkflowsDeleteWorkflow

	assert.Equal(t, "delete-workflow", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "id"})
}
