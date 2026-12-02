//go:build unit

package apiaccess

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestAPIAccessSearch(t *testing.T) {
	command := CmdAPIAccessSearch

	assert.Equal(t, "apiAccessSearchKeys", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"types"})
}
