//go:build unit

package organization

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestOrganizationAccount(t *testing.T) {
	command := CmdOrganizationAccount

	assert.Equal(t, "account", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"id"})
}
