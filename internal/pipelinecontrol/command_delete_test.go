//go:build unit

package pipelinecontrol

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestPipelinecontrolDelete(t *testing.T) {
	command := CmdPipelinecontrolDelete

	assert.Equal(t, "delete", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"id", "//"})
}
