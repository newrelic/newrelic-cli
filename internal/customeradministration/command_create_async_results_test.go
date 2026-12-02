//go:build unit

package customeradministration

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestGetOrganizationCreateAsyncResults(t *testing.T) {
	command := CmdGetOrganizationCreateAsyncResults

	assert.Equal(t, "getOrganizationCreateAsyncResults", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{})
}
