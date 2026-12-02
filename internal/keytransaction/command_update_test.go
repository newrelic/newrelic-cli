//go:build unit

package keytransaction

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestKeyTransactionUpdate(t *testing.T) {
	command := CmdKeyTransactionUpdate

	assert.Equal(t, "update", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"guid", "name"})
}
