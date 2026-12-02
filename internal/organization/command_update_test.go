//go:build unit

package organization

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestOrganizationUpdate(t *testing.T) {
	command := CmdOrganizationUpdate

	assert.Equal(t, "update", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"organizationId"})
}
