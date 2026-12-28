//go:build unit
// +build unit

package fleetcontrol

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateUpdateDeploymentFlags(t *testing.T) {
	t.Run("rejects the legacy flag and points to --agent", func(t *testing.T) {
		err := validateUpdateDeploymentFlags(UpdateDeploymentFlags{
			DeploymentID:            "deployment_abc123",
			ConfigurationVersionIDs: []string{"version_1", "version_2"},
		})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "--configuration-version-ids is no longer supported")
		assert.Contains(t, err.Error(), "--agent")
	})

	t.Run("rejects the legacy flag even when --agent is also set", func(t *testing.T) {
		err := validateUpdateDeploymentFlags(UpdateDeploymentFlags{
			DeploymentID:            "deployment_abc123",
			Agent:                   []string{"NRInfra:1.71.0:version_1"},
			ConfigurationVersionIDs: []string{"version_2"},
		})

		require.Error(t, err)
	})

	t.Run("accepts --agent", func(t *testing.T) {
		err := validateUpdateDeploymentFlags(UpdateDeploymentFlags{
			DeploymentID: "deployment_abc123",
			Agent:        []string{"NRInfra:1.71.0:version_1,version_2"},
		})

		assert.NoError(t, err)
	})

	t.Run("accepts an update with no agent flags", func(t *testing.T) {
		err := validateUpdateDeploymentFlags(UpdateDeploymentFlags{
			DeploymentID: "deployment_abc123",
			Name:         "Updated Deployment Name",
		})

		assert.NoError(t, err)
	})
}
