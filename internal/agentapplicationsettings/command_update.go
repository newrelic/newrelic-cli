package agentapplicationsettings

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/agentapplications"
	"github.com/newrelic/newrelic-client-go/v2/pkg/common"
)

var (
	updateGUID  string
	updateAlias string
	updateName  string
)

var CmdSettingsUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update agent application settings",
	Long:    "Update agent application settings for a New Relic application identified by its entity GUID.",
	Example: "newrelic agentapplicationsettings update --guid <entityGUID> --alias my-app --name my-app-name",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		settings := agentapplications.AgentApplicationSettingsUpdateInput{
			Alias: updateAlias,
			Name:  updateName,
		}
		result, err := client.NRClient.AgentApplications.AgentApplicationSettingsUpdateWithContext(utils.SignalCtx, common.EntityGUID(updateGUID), settings)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdSettingsUpdate)
	CmdSettingsUpdate.Flags().StringVar(&updateGUID, "guid", "", "The entity GUID of the application to update")
	CmdSettingsUpdate.Flags().StringVar(&updateAlias, "alias", "", "The alias for the application")
	CmdSettingsUpdate.Flags().StringVar(&updateName, "name", "", "The name of the application")
	utils.LogIfError(CmdSettingsUpdate.MarkFlagRequired("guid"))
}
