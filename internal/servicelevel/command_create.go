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
	createEntityGUID  string
	createName        string
	createDescription string
	createAccountID   int
)

var CmdCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a New Relic service level indicator",
	Long:    "Create a New Relic service level indicator for the specified entity.",
	Example: `newrelic servicelevel create --entityGuid <guid> --name "My SLI" --accountId 12345`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicelevel.ServiceLevelIndicatorCreateInput{
			Name:        createName,
			Description: createDescription,
			Events: servicelevel.ServiceLevelEventsCreateInput{
				AccountID: createAccountID,
			},
		}
		result, err := client.NRClient.ServiceLevel.ServiceLevelCreateWithContext(utils.SignalCtx, common.EntityGUID(createEntityGUID), input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreate)
	CmdCreate.Flags().StringVar(&createEntityGUID, "entityGuid", "", "The entity GUID for which to create the service level indicator")
	CmdCreate.Flags().StringVar(&createName, "name", "", "The name of the service level indicator")
	CmdCreate.Flags().StringVar(&createDescription, "description", "", "The description of the service level indicator")
	CmdCreate.Flags().IntVar(&createAccountID, "accountId", 0, "The account ID associated with the service level events")
	utils.LogIfError(CmdCreate.MarkFlagRequired("entityGuid"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("accountId"))
}
