//go:build unit

package synthetics

import (
	"testing"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/stretchr/testify/assert"
)

func TestUpdateCertCheckMonitor(t *testing.T) {
	command := CmdUpdateCertCheckMonitor

	assert.Equal(t, "update-cert-check-monitor", command.Name())
	assert.True(t, command.HasFlags())
	testcobra.CheckCobraMetadata(t, command)
	testcobra.CheckCobraRequiredFlags(t, command, []string{"guid"})
}
