//go:build unit

package nrqldroprules

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestNrqldroprulesList(t *testing.T) {
	command := CmdNrqldroprulesList

	assert.Equal(t, "list", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId"})
}
