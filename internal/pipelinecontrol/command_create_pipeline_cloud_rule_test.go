//go:build unit

package pipelinecontrol

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCreatePipelineCloudRule(t *testing.T) {
	command := CmdCreatePipelineCloudRule

	assert.Equal(t, "create-pipeline-cloud-rule", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"name", "nrql"})
}
