//go:build unit

package customeradministration

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestGetAccountShares(t *testing.T) {
	command := CmdGetAccountShares

	assert.Equal(t, "getAccountShares", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountIdEq"})
}
