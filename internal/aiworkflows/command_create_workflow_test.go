//go:build unit

package aiworkflows

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestWorkflowsCreate(t *testing.T) {
	command := CmdWorkflowsCreate

	assert.Equal(t, "create", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "name", "destinationsEnabled", "enrichmentsEnabled", "mutingRulesHandling", "workflowEnabled"})
}
