//go:build unit

package aiworkflows

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestWorkflowsUpdate(t *testing.T) {
	command := CmdWorkflowsUpdate

	assert.Equal(t, "update", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "destinationsEnabled", "enrichmentsEnabled", "mutingRulesHandling", "name", "workflowEnabled"})
}
