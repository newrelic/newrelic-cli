//go:build unit

package entitymanagement

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestAddCollectionMembers(t *testing.T) {
	command := CmdAddCollectionMembers

	assert.Equal(t, "add-collection-members", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"id", "members"})
}
