//go:build unit

package scorecards

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestUpdateScorecard(t *testing.T) {
	command := CmdUpdateScorecard

	assert.Equal(t, "update-scorecard", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"id", "name"})
}
