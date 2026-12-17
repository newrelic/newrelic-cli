//go:build unit

package organization

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestOrganizationGetWorkflow(t *testing.T) {
	command := CmdOrganizationGetWorkflow

	assert.Equal(t, "get-workflow", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"name", "version"})
}
