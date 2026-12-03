package nrqlmacros

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/nrqlmacros"
)

var (
	createExpression    string
	createName          string
	createNumParameters int
	createScopeID       string
	createScopeType     string
)

var CmdCreate = &cobra.Command{
	Use:   "create",
	Short: "Create a new NRQL macro",
	Long:  "Create a new NRQL macro entity in New Relic entity management.",
	Example: `newrelic nrqlmacros create --name my-macro --expression "SELECT count(*) FROM Transaction"
newrelic nrqlmacros create --name my-macro --expression "SELECT count(*) FROM Transaction" --scopeId <id> --scopeType ACCOUNT`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := nrqlmacros.EntityManagementNRQLMacroEntityCreateInput{
			Expression:    createExpression,
			Name:          createName,
			NumParameters: createNumParameters,
		}

		if createScopeID != "" || createScopeType != "" {
			input.Scope = nrqlmacros.EntityManagementScopedReferenceInput{
				ID:   createScopeID,
				Type: nrqlmacros.EntityManagementEntityScope(createScopeType),
			}
		}

		result, err := client.NRClient.Nrqlmacros.EntityManagementCreateNRQLMacroWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdCreate)

	CmdCreate.Flags().StringVar(&createExpression, "expression", "", "The NRQL expression for the macro")
	CmdCreate.Flags().StringVar(&createName, "name", "", "The name of the NRQL macro")
	CmdCreate.Flags().IntVar(&createNumParameters, "numParameters", 0, "The number of parameters for the macro")
	CmdCreate.Flags().StringVar(&createScopeID, "scopeId", "", "The ID of the scope for the macro")
	CmdCreate.Flags().StringVar(&createScopeType, "scopeType", "", "The type of the scope for the macro")

	utils.LogIfError(CmdCreate.MarkFlagRequired("expression"))
	utils.LogIfError(CmdCreate.MarkFlagRequired("name"))
}
