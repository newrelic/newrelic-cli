package pathpoint

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/pathpoint"
)

var (
	createName        string
	createCategory    string
	createDescription string
	createScopeID     int
	createScopeType   string
)

var CmdCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a new PathPoint flow",
	Long:    "Create a new PathPoint flow with the specified name and scope.",
	Example: `newrelic pathpoint create --name my-flow --id 12345 --type ACCOUNT`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		flowInput := pathpoint.PathPointFlowInput{
			Name:        createName,
			Category:    createCategory,
			Description: createDescription,
		}
		scopeInput := pathpoint.PathPointScopeInput{
			ID:   createScopeID,
			Type: pathpoint.PathPointScopeType(createScopeType),
		}
		result, err := client.NRClient.PathPoint.PathPointCreateWithContext(utils.SignalCtx, flowInput, scopeInput)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreate)

	CmdCreate.Flags().StringVar(&createName, "name", "", "Name of the PathPoint flow")
	CmdCreate.Flags().StringVar(&createCategory, "category", "", "Category of the PathPoint flow")
	CmdCreate.Flags().StringVar(&createDescription, "description", "", "Description of the PathPoint flow")
	CmdCreate.Flags().IntVar(&createScopeID, "id", 0, "Scope ID for the PathPoint flow")
	CmdCreate.Flags().StringVar(&createScopeType, "type", "", "Scope type for the PathPoint flow")

	utils.LogIfError(CmdCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("id"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("type"))
}
