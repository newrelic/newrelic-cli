//go:build unit

package alerts

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestSearchCompoundConditions(t *testing.T) {
	command := CmdSearchCompoundConditions

	assert.Equal(t, "search-compound-conditions", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId"})
}
