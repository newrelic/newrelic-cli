//go:build unit

package customeradministration

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCustomerAdministrationGetContracts(t *testing.T) {
	command := CmdCustomerAdministrationGetContracts

	assert.Equal(t, "get-contracts", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"cursor"})
}
