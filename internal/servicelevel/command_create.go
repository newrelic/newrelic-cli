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
	createFacets      []string
)

var CmdCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a New Relic service level indicator",
	Long:    "Create a New Relic service level indicator for the specified entity.",
	Example: `newrelic servicelevel create --entityGuid MXxBUE18QVBQTElDQVRJT058MQ --name "My SLI" --accountId 12345 --facets "[]"`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := servicelevel.ServiceLevelIndicatorCreateInput{
			Name:        createName,
			Description: createDescription,
			Events: servicelevel.ServiceLevelEventsCreateInput{
				AccountID: createAccountID,
				Facets:    createFacets,
			},
		}
		result, err := client.NRClient.ServiceLevel.ServiceLevelCreateWithContext(utils.SignalCtx, common.EntityGUID(createEntityGUID), input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreate)

	CmdCreate.Flags().StringVar(&createEntityGUID, "entityGuid", "", "The entity GUID to associate the service level indicator with")
	CmdCreate.Flags().StringVar(&createName, "name", "", "The name of the service level indicator")
	CmdCreate.Flags().StringVar(&createDescription, "description", "", "The description of the service level indicator")
	CmdCreate.Flags().IntVar(&createAccountID, "accountId", 0, "The account ID for the service level events")
	CmdCreate.Flags().StringSliceVar(&createFacets, "facets", []string{}, "The facets for the service level events")

	utils.LogIfError(CmdCreate.MarkFlagRequired("entityGuid"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("facets"))
}
