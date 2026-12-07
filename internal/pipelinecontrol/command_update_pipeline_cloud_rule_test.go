//go:build unit

package pipelinecontrol

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestUpdatePipelineCloudRule(t *testing.T) {
	command := CmdUpdatePipelineCloudRule

	assert.Equal(t, "update-pipeline-cloud-rule", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"id", "version", "description"})
}
