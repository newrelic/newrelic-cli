package servicelevel

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/common"
	"github.com/newrelic/newrelic-client-go/v2/pkg/servicelevel"
)

var (
	updateGUID        string
	updateID          string
	updateName        string
	updateDescription string
)

var CmdServiceLevelUpdate = &cobra.Command{
	Use:     "update",
	Short:   "Update a New Relic service level indicator",
	Long:    "Update a New Relic service level indicator for the specified entity.",
	Example: `newrelic servicelevel update --guid MXxBUE18QVBQTElDQVRJT058MQ --id abc123 --name "My Updated SLI"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicelevel.ServiceLevelIndicatorUpdateInput{
			Name:        updateName,
			Description: updateDescription,
		}
		result, err := client.NRClient.ServiceLevel.ServiceLevelUpdateWithContext(utils.SignalCtx, common.EntityGUID(updateGUID), updateID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdServiceLevelUpdate)

	CmdServiceLevelUpdate.Flags().StringVar(&updateGUID, "guid", "", "The entity GUID of the service level indicator to update")
	CmdServiceLevelUpdate.Flags().StringVar(&updateID, "id", "", "The ID of the service level indicator to update")
	CmdServiceLevelUpdate.Flags().StringVar(&updateName, "name", "", "The updated name of the service level indicator")
	CmdServiceLevelUpdate.Flags().StringVar(&updateDescription, "description", "", "The updated description of the service level indicator")

	utils.LogIfError(CmdServiceLevelUpdate.MarkFlagRequired("guid"))
	utils.LogIfError(CmdServiceLevelUpdate.MarkFlagRequired("id"))
	utils.LogIfError(CmdServiceLevelUpdate.MarkFlagRequired("name"))
}
