package aimonitoring

import (
	"context"
	"errors"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
)

var (
	playgroundModelsProviderName string
	playgroundModelsProviderType string
)

var cmdPlaygroundModels = &cobra.Command{
	Use:   "models",
	Short: "List the models an AI Monitoring playground run can use",
	Long: `List the models an AI Monitoring playground run can use

The models command lists the models of the model providers configured in the
active account. For every model it shows the provider, the model id, the name,
the capabilities and the parameters (such as temperature) with their limits.

  --provider-name  only the provider you saved under this name
  --provider-type  only providers of this type, such as OPENAI or ANTHROPIC

Without a flag the models of every provider are listed. With only
--provider-type the providers of the account are not read, so the entries have
no provider id; a run needs the provider id (providerId) of the provider you
saved, so use --provider-name or no flag to find it.

A model that has passed its expiration date is not listed.
`,
	Example: `newrelic aimonitoring playground models
newrelic aimonitoring playground models --provider-name my-openai
newrelic aimonitoring playground models --provider-type OPENAI`,
	Args:   cobra.NoArgs,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		models, err := runPlaygroundModels(utils.SignalCtx, playgroundModelsProviderName, playgroundModelsProviderType)
		err = explainModelsError(err)

		if errors.Is(err, errPlaygroundNoProvider) {
			log.Warn(err.Error())
			err = nil
		}

		utils.LogIfFatal(err)

		utils.LogIfFatal(output.Print(models))
	},
}

// errPlaygroundModelsNotAvailable is what "models" says when NerdGraph refuses the model list or the provider
// type, which a user API key cannot read yet.
var errPlaygroundModelsNotAvailable = errors.New("failed to list models: listing models isn't available for your API key yet. " +
	"`playground run` still works: type the model id, or pick one you used before")

// explainModelsError replaces NerdGraph's schema error ("Cannot query field ...") with an explanation, as the dataset
// commands do when the feature is not enabled. Any other error is returned as it is.
func explainModelsError(err error) error {
	if isFieldNotReadableError(err) {
		return errPlaygroundModelsNotAvailable
	}

	return err
}

func runPlaygroundModels(ctx context.Context, providerName, providerType string) ([]playgroundModel, error) {
	accountID := configAPI.RequireActiveProfileAccountID()
	graph := func(ctx context.Context, query string, variables map[string]interface{}, resp interface{}) error {
		return client.NRClient.NerdGraph.QueryWithResponseAndContext(ctx, query, variables, resp)
	}

	return listPlaygroundModels(ctx, graph, accountID, providerName, providerType)
}

func init() {
	cmdPlayground.AddCommand(cmdPlaygroundModels)

	cmdPlaygroundModels.Flags().StringVar(&playgroundModelsProviderName, "provider-name", "", "only the provider saved under this name")
	cmdPlaygroundModels.Flags().StringVar(&playgroundModelsProviderType, "provider-type", "", "only providers of this type, such as OPENAI")
}
