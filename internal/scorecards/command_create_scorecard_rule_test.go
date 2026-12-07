//go:build unit

package scorecards

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestScorecardsCreateScorecardRule(t *testing.T) {
	command := CmdScorecardsCreateScorecardRule

	assert.Equal(t, "create-scorecard-rule", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"name", "scorecardId"})
}
