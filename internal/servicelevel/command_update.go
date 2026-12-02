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
	Short:   "Update a New Relic Service Level Indicator",
	Long:    "Update a New Relic Service Level Indicator for the specified entity.",
	Example: `newrelic servicelevel update --guid <entityGuid> --id <sliId> --name my-sli --description "updated description"`,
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
	CmdServiceLevelUpdate.Flags().StringVar(&updateGUID, "guid", "", "The entity GUID of the Service Level Indicator")
	CmdServiceLevelUpdate.Flags().StringVar(&updateID, "id", "", "The ID of the Service Level Indicator to update")
	CmdServiceLevelUpdate.Flags().StringVar(&updateName, "name", "", "The updated name of the Service Level Indicator")
	CmdServiceLevelUpdate.Flags().StringVar(&updateDescription, "description", "", "The updated description of the Service Level Indicator")
	utils.LogIfError(CmdServiceLevelUpdate.MarkFlagRequired("guid"))
	utils.LogIfError(CmdServiceLevelUpdate.MarkFlagRequired("id"))
	utils.LogIfError(CmdServiceLevelUpdate.MarkFlagRequired("name"))
}
