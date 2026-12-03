//go:build unit

package customeradministration

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCustomerAdministrationGetOrganizations(t *testing.T) {
	command := CmdCustomerAdministrationGetOrganizations

	assert.Equal(t, "get-organizations", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"cursor"})
}
