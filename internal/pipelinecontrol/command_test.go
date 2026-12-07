//go:build unit

package pipelinecontrol

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestCommand(t *testing.T) {
	command := Command

	assert.Equal(t, "pipelinecontrol", command.Name())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{})
}
