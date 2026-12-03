//go:build unit

package scorecards

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestUpdateTeamsOrganizationSettings(t *testing.T) {
	command := CmdUpdateTeamsOrganizationSettings

	assert.Equal(t, "update-teams-organization-settings", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"id", "name"})
}
