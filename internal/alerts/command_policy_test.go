//go:build unit

package alerts

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestAlertsPolicy(t *testing.T) {
	command := CmdAlertsPolicy

	assert.Equal(t, "policy", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "id"})
}
