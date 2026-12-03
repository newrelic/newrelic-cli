package nrqldroprules

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	deleteAccountID int
	deleteRuleIDs   []string
)

var CmdDelete = &cobra.Command{
	Use:     "delete",
	Short:   "Delete NRQL drop rules",
	Long:    "Delete one or more NRQL drop rules for the specified account.",
	Example: "newrelic nrqldroprules delete --accountId 12345 --ruleIds rule1,rule2",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		result, err := client.NRClient.Nrqldroprules.NRQLDropRulesDeleteWithContext(utils.SignalCtx, deleteAccountID, deleteRuleIDs)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDelete)
	CmdDelete.Flags().IntVar(&deleteAccountID, "accountId", 0, "The account ID from which to delete the drop rules")
	CmdDelete.Flags().StringSliceVar(&deleteRuleIDs, "ruleIds", []string{}, "The IDs of the drop rules to delete")
	utils.LogIfError(CmdDelete.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdDelete.MarkFlagRequired("ruleIds"))
}
