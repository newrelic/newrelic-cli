//go:build unit

package organization

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestOrganizationGetCreateAsyncResults(t *testing.T) {
	command := CmdOrganizationGetCreateAsyncResults

	assert.Equal(t, "get-create-async-results", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"jobId"})
}
