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

var CmdWorkflowCreate = &cobra.Command{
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
	Command.AddCommand(CmdWorkflowCreate)

	CmdWorkflowCreate.Flags().IntVar(&createAccountID, "accountId", 0, "The account ID to create the workflow in")
	CmdWorkflowCreate.Flags().StringVar(&createDestinationConfigurationsJSON, "destinationConfigurations", "", "JSON array of destination configuration inputs")
	CmdWorkflowCreate.Flags().BoolVar(&createDestinationsEnabled, "destinationsEnabled", false, "Whether destinations are enabled for this workflow")
	CmdWorkflowCreate.Flags().StringVar(&createEnrichmentsJSON, "enrichments", "", "JSON object of enrichments input")
	CmdWorkflowCreate.Flags().BoolVar(&createEnrichmentsEnabled, "enrichmentsEnabled", false, "Whether enrichments are enabled for this workflow")
	CmdWorkflowCreate.Flags().StringVar(&createIssuesFilterJSON, "issuesFilter", "", "JSON object of issues filter input")
	CmdWorkflowCreate.Flags().StringVar(&createMutingRulesHandling, "mutingRulesHandling", "", "How muting rules are handled for this workflow")
	CmdWorkflowCreate.Flags().StringVar(&createName, "name", "", "The name of the workflow")
	CmdWorkflowCreate.Flags().BoolVar(&createWorkflowEnabled, "workflowEnabled", false, "Whether the workflow is enabled")

	utils.LogIfError(CmdWorkflowCreate.MarkFlagRequired("accountId"))
	utils.LogIfError(CmdWorkflowCreate.MarkFlagRequired("destinationsEnabled"))
	utils.LogIfError(CmdWorkflowCreate.MarkFlagRequired("enrichmentsEnabled"))
	utils.LogIfError(CmdWorkflowCreate.MarkFlagRequired("mutingRulesHandling"))
	utils.LogIfError(CmdWorkflowCreate.MarkFlagRequired("name"))
	utils.LogIfError(CmdWorkflowCreate.MarkFlagRequired("workflowEnabled"))
}
