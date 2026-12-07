//go:build unit

package scorecards

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestScorecardsCreateCollection(t *testing.T) {
	command := CmdScorecardsCreateCollection

	assert.Equal(t, "create-collection", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"name"})
}
