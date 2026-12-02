//go:build unit

package entityrelationship

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestEntityRelationshipCreateOrReplace(t *testing.T) {
	command := CmdEntityRelationshipCreateOrReplace

	assert.Equal(t, "create-or-replace", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"sourceEntityGuid", "targetEntityGuid", "relationtype"})
}
