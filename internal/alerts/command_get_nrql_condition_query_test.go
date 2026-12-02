//go:build unit

package alerts

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestAlertsGetNrqlConditionQuery(t *testing.T) {
	command := CmdAlertsGetNrqlConditionQuery

	assert.Equal(t, "get-nrql-condition-query", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"accountId", "conditionId"})
}
