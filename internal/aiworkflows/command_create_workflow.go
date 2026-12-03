package aiworkflows

import (
	"encoding/json"

	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/workflows"
)

var (
	createAccountID                     int
	createDestinationConfigurationsJSON string
	createDestinationsEnabled           bool
	createEnrichmentsJSON               string
	createEnrichmentsEnabled            bool
	createIssuesFilterJSON              string
	createMutingRulesHandling           string
	createName                          string
	createWorkflowEnabled               bool
)

var CmdWorkflowsCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a New Relic AI workflow",
	Long:    "Create a New Relic AI workflow with the specified configuration.",
	Example: `newrelic aiworkflows create --accountId 12345 --name my-workflow --destinationsEnabled true --enrichmentsEnabled true --mutingRulesHandling DONT_NOTIFY_FULLY_MUTED_ISSUES --workflowEnabled true`,
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := workflows.AiWorkflowsCreateWorkflowInput{
			DestinationsEnabled: createDestinationsEnabled,
			EnrichmentsEnabled:  createEnrichmentsEnabled,
			MutingRulesHandling: workflows.AiWorkflowsMutingRulesHandling(createMutingRulesHandling),
			Name:                createName,
			WorkflowEnabled:     createWorkflowEnabled,
		}

		if createDestinationConfigurationsJSON != "" {
			var destConfigs []workflows.AiWorkflowsDestinationConfigurationInput
			utils.LogIfFatal(json.Unmarshal([]byte(createDestinationConfigurationsJSON), &destConfigs))
			input.DestinationConfigurations = destConfigs
		}

		if createEnrichmentsJSON != "" {
			var enrichments workflows.AiWorkflowsEnrichmentsInput
			utils.LogIfFatal(json.Unmarshal([]byte(createEnrichmentsJSON), &enrichments))
			input.Enrichments = &enrichments
		}

		if createIssuesFilterJSON != "" {
			var issuesFilter workflows.AiWorkflowsFilterInput
			utils.LogIfFatal(json.Unmarshal([]byte(createIssuesFilterJSON), &issuesFilter))
			input.IssuesFilter = issuesFilter
		}

		result, err := client.NRClient.Workflows.AiWorkflowsCreateWorkflowWithContext(utils.SignalCtx, createAccountID, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdWorkflowsCreate)

	CmdWorkflowsCreate.Flags().IntVar(&createAccountID, "accountId", 0, "The account ID to create the workflow in")
	utils.LogIfError(CmdWorkflowsCreate.MarkFlagRequired("accountId"))

	CmdWorkflowsCreate.Flags().StringVar(&createDestinationConfigurationsJSON, "destinationConfigurations", "", "JSON array of destination configuration inputs")

	CmdWorkflowsCreate.Flags().BoolVar(&createDestinationsEnabled, "destinationsEnabled", true, "Whether destinations are enabled for this workflow")
	utils.LogIfError(CmdWorkflowsCreate.MarkFlagRequired("destinationsEnabled"))

	CmdWorkflowsCreate.Flags().StringVar(&createEnrichmentsJSON, "enrichments", "", "JSON object of enrichments input")

	CmdWorkflowsCreate.Flags().BoolVar(&createEnrichmentsEnabled, "enrichmentsEnabled", false, "Whether enrichments are enabled for this workflow")
	utils.LogIfError(CmdWorkflowsCreate.MarkFlagRequired("enrichmentsEnabled"))

	CmdWorkflowsCreate.Flags().StringVar(&createIssuesFilterJSON, "issuesFilter", "", "JSON object of issues filter input")

	CmdWorkflowsCreate.Flags().StringVar(&createMutingRulesHandling, "mutingRulesHandling", "", "How muting rules are handled (e.g. DONT_NOTIFY_FULLY_MUTED_ISSUES)")
	utils.LogIfError(CmdWorkflowsCreate.MarkFlagRequired("mutingRulesHandling"))

	CmdWorkflowsCreate.Flags().StringVar(&createName, "name", "", "The name of the workflow")
	utils.LogIfError(CmdWorkflowsCreate.MarkFlagRequired("name"))

	CmdWorkflowsCreate.Flags().BoolVar(&createWorkflowEnabled, "workflowEnabled", true, "Whether the workflow is enabled")
	utils.LogIfError(CmdWorkflowsCreate.MarkFlagRequired("workflowEnabled"))
}
