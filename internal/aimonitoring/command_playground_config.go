package aimonitoring

import (
	"context"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"

	"github.com/newrelic/newrelic-cli/internal/client"
	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	playgroundConfigRunID      string
	playgroundConfigOutputFile string
)

var cmdPlaygroundConfig = &cobra.Command{
	Use:   "config",
	Short: "Get the config an AI Monitoring playground run used",
	Long: `Get the config an AI Monitoring playground run used

The config command reads the configuration that was stored with a run and prints
it in the shape the playground run input takes (variations, inputs, evaluators
and dataset), without the playground entity, so that it can be edited and run
again. The stored model parameters are printed as modelParams.

Without --output-file the config is printed to stdout, in the output format that
is set (JSON by default). With --output-file it is written to that file as JSON,
readable by you only, and nothing is printed to stdout. An existing file is never
replaced.

The config holds the prompts and the input values of the run exactly as they
were stored. They may contain sensitive data: check the config before you share it.

Runs are found up to 365 days back, as far as the account keeps its events.
Warnings go to stderr.
`,
	Example: `newrelic aimonitoring playground config --run-id <runId>
newrelic aimonitoring playground config --run-id <runId> --output-file config.json`,
	Args:   cobra.NoArgs,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := runPlaygroundConfig(utils.SignalCtx, playgroundConfigRunID, playgroundConfigOutputFile)
		utils.LogIfFatal(err)

		if playgroundConfigOutputFile != "" {
			log.Infof("config of run %s written to %s", playgroundConfigRunID, playgroundConfigOutputFile)

			return
		}

		utils.LogIfFatal(output.Print(cfg))
	},
}

func runPlaygroundConfig(ctx context.Context, runID, outputFile string) (playgroundRunInput, error) {
	if err := validatePlaygroundRunID(runID); err != nil {
		return playgroundRunInput{}, err
	}

	accountID := configAPI.RequireActiveProfileAccountID()
	nrql := func(ctx context.Context, query string) ([]nrdb.NRDBResult, error) {
		res, queryErr := client.NRClient.Nrdb.QueryWithContext(ctx, accountID, nrdb.NRQL(query))
		if queryErr != nil {
			return nil, queryErr
		}

		return res.Results, nil
	}

	cfg, warnings, err := loadPlaygroundConfig(ctx, nrql, runID)
	if err != nil {
		return playgroundRunInput{}, err
	}

	if outputFile != "" {
		if err := writePlaygroundConfigFile(outputFile, cfg); err != nil {
			return playgroundRunInput{}, err
		}
	}

	for _, w := range warnings {
		log.Warn(w)
	}
	log.Warn("the config holds the prompts and input values exactly as they were stored: check it for sensitive data before you share it")

	return cfg, nil
}

func init() {
	cmdPlayground.AddCommand(cmdPlaygroundConfig)

	cmdPlaygroundConfig.Flags().StringVar(&playgroundConfigRunID, "run-id", "", "the ID of the playground run")
	cmdPlaygroundConfig.Flags().StringVar(&playgroundConfigOutputFile, "output-file", "", "write the config to this file (JSON) instead of printing it")
	utils.LogIfError(cmdPlaygroundConfig.MarkFlagRequired("run-id"))
}
