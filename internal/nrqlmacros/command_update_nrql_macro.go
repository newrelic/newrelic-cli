package nrqlmacros

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/nrqlmacros"
)

var (
	updateID            string
	updateExpression    string
	updateNumParameters int
	updateHasNumParams  bool
)

var CmdUpdate = &cobra.Command{
	Use:   "update",
	Short: "Update an existing NRQL macro",
	Long:  "Update an existing NRQL macro entity in New Relic entity management.",
	Example: `newrelic nrqlmacros update --id <id> --expression "SELECT count(*) FROM Transaction"
newrelic nrqlmacros update --id <id> --expression "SELECT count(*) FROM Transaction" --numParameters 2`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := nrqlmacros.EntityManagementNRQLMacroEntityUpdateInput{
			Expression: updateExpression,
		}

		if cmd.Flags().Changed("numParameters") {
			input.NumParameters = &updateNumParameters
		}

		result, err := client.NRClient.Nrqlmacros.EntityManagementUpdateNRQLMacroWithContext(utils.SignalCtx, updateID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdUpdate)

	CmdUpdate.Flags().StringVar(&updateID, "id", "", "The ID of the NRQL macro to update")
	CmdUpdate.Flags().StringVar(&updateExpression, "expression", "", "The updated NRQL expression for the macro")
	CmdUpdate.Flags().IntVar(&updateNumParameters, "numParameters", 0, "The updated number of parameters for the macro")

	utils.LogIfError(CmdUpdate.MarkFlagRequired("id"))
}
