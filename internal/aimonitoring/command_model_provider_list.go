package aimonitoring

import (
	"fmt"
	"strconv"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	configAPI "github.com/newrelic/newrelic-cli/internal/config/api"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

const modelProviderSearchQuery = `query(
	$cursor: String,
) { actor { entityManagement { entitySearch(
	cursor: $cursor,
	query: "type = 'AI_PROVIDER_CONFIG'",
) {
	nextCursor
	entities {
		... on EntityManagementAiProviderConfigEntity {
			id
			name
			description
			enabled
			scope {
				id
				type
			}
		}
	}
} } } }`

var cmdModelProvider = &cobra.Command{
	Use:     "model-provider",
	Short:   "Interact with New Relic AI Monitoring model providers",
	Example: "newrelic aimonitoring model-provider --help",
	Long:    "Interact with New Relic AI Monitoring model providers",
}

var cmdModelProviderList = &cobra.Command{
	Use:   "list",
	Short: "List the model providers configured for AI Monitoring evaluations",
	Long: `List the model providers configured for AI Monitoring evaluations

The list command returns every model provider configured in the current
account.
`,
	Example: "newrelic aimonitoring model-provider list --accountId 12345678",
	PreRun:  client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		accountID := configAPI.RequireActiveProfileAccountID()

		results, err := listModelProviders(accountID)
		utils.LogIfFatal(err)

		utils.LogIfFatal(output.Print(results))
	},
}

type modelProvider struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

type modelProviderSearchResponse struct {
	Actor struct {
		EntityManagement struct {
			EntitySearch struct {
				NextCursor string `json:"nextCursor"`
				Entities   []struct {
					ID          string                                       `json:"id"`
					Name        string                                       `json:"name"`
					Description string                                       `json:"description"`
					Enabled     *bool                                        `json:"enabled"`
					Scope       aimonitoring.EntityManagementScopedReference `json:"scope"`
				} `json:"entities"`
			} `json:"entitySearch"`
		} `json:"entityManagement"`
	} `json:"actor"`
}

func listModelProviders(accountID int) ([]modelProvider, error) {
	account := strconv.Itoa(accountID)
	providers := []modelProvider{}

	var cursor *string
	for range maxEntitySearchPages {
		var resp modelProviderSearchResponse
		vars := map[string]interface{}{"cursor": cursor}
		if err := client.NRClient.NerdGraph.QueryWithResponseAndContext(utils.SignalCtx, modelProviderSearchQuery, vars, &resp); err != nil {
			return nil, fmt.Errorf("failed to list model providers: %w", err)
		}

		search := resp.Actor.EntityManagement.EntitySearch
		for _, e := range search.Entities {
			if e.Scope.Type != aimonitoring.EntityManagementEntityScopeTypes.ACCOUNT || e.Scope.ID != account {
				continue
			}
			providers = append(providers, modelProvider{
				ID:          e.ID,
				Name:        e.Name,
				Description: e.Description,
				Enabled:     e.Enabled == nil || *e.Enabled,
			})
		}

		if search.NextCursor == "" {
			break
		}
		cursor = &search.NextCursor
	}

	if len(providers) == 0 {
		log.Infof("no AI Monitoring model providers were found in account %d", accountID)
	}

	return providers, nil
}

func init() {
	Command.AddCommand(cmdModelProvider)

	cmdModelProvider.AddCommand(cmdModelProviderList)
}
