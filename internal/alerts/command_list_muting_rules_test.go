//go:build unit

package alerts

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestAlertsListMutingRules(t *testing.T) {
	command := CmdAlertsListMutingRules

	assert.Equal(t, "list-muting-rules", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId"})
}
