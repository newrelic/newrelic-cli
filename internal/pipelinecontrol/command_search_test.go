//go:build unit

package pipelinecontrol

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestPipelinecontrolSearch(t *testing.T) {
	command := CmdPipelinecontrolSearch

	assert.Equal(t, "search", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"cursor", "query"})
}
