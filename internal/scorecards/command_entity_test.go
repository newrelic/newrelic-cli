//go:build unit

package scorecards

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestScorecardsCollectionsContainingEntity(t *testing.T) {
	command := CmdScorecardsCollectionsContainingEntity

	assert.Equal(t, "collections-containing-entity", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"entityId"})
}
