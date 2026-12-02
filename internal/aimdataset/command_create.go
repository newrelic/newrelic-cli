package aimdataset

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

var (
	createDescription string
	createMessage     string
	createMode        string
	createName        string
)

var CmdDatasetCreate = &cobra.Command{
	Use:     "create",
	Short:   "Create a new AIM dataset",
	Long:    "Create a new AIM dataset with the specified name, mode, and optional metadata.",
	Example: "newrelic aimdataset create --name my-dataset --mode GOLDEN",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		input := aimonitoring.AimDatasetCreateInput{
			Description: createDescription,
			Message:     createMessage,
			Mode:        aimonitoring.AimDatasetMode(createMode),
			Name:        createName,
		}
		result, err := client.NRClient.AIMonitoring.AimDatasetCreateWithContext(utils.SignalCtx, input)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdDatasetCreate)

	CmdDatasetCreate.Flags().StringVar(&createDescription, "description", "", "Description of the dataset (optional)")
	CmdDatasetCreate.Flags().StringVar(&createMessage, "message", "", "Message for the dataset (optional)")
	CmdDatasetCreate.Flags().StringVar(&createMode, "mode", "", "Mode of the dataset (REQUIRED)")
	CmdDatasetCreate.Flags().StringVar(&createName, "name", "", "Name of the dataset (REQUIRED)")

	utils.LogIfError(CmdDatasetCreate.MarkFlagRequired("mode"))
	utils.LogIfError(CmdDatasetCreate.MarkFlagRequired("name"))
}
