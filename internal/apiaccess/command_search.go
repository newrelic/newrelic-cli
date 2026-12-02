package apiaccess

import (
	"github.com/spf13/cobra"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/output"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/apiaccess"
)

var (
	searchTypes        []string
	searchAccountIDs   []int
	searchIngestTypes  []string
	searchUserIDs      []int
	searchNameContains string
)

var CmdAPIAccessSearch = &cobra.Command{
	Use:   "apiAccessSearchKeys",
	Short: "Search API access keys by type and optional scope filters.",
	Long:  "Search API access keys scoped to the current actor, filtered by key type and optional scope criteria such as account IDs, ingest types, user IDs, and name.",
	Example: `newrelic apiAccess apiAccessSearchKeys --types INGEST
newrelic apiAccess apiAccessSearchKeys --types USER --accountIds 12345`,
	PreRun: client.RequireClient,
	Run: func(cmd *cobra.Command, args []string) {
		keyTypes := make([]apiaccess.APIAccessKeyType, len(searchTypes))
		for i, t := range searchTypes {
			keyTypes[i] = apiaccess.APIAccessKeyType(t)
		}

		ingestTypes := make([]apiaccess.APIAccessIngestKeyType, len(searchIngestTypes))
		for i, t := range searchIngestTypes {
			ingestTypes[i] = apiaccess.APIAccessIngestKeyType(t)
		}

		scope := apiaccess.APIAccessKeySearchScope{
			AccountIDs:  searchAccountIDs,
			IngestTypes: ingestTypes,
			UserIDs:     searchUserIDs,
		}

		if searchNameContains != "" {
			scope.Name = &apiaccess.APIAccessKeyNameQuery{
				Contains: searchNameContains,
			}
		}

		params := apiaccess.APIAccessKeySearchQuery{
			Scope: scope,
			Types: keyTypes,
		}

		result, err := client.NRClient.APIAccess.SearchAPIAccessKeysWithContext(utils.SignalCtx, params)
		utils.LogIfFatal(err)
		utils.LogIfFatal(output.Print(result))
	},
}

func init() {
	Command.AddCommand(CmdAPIAccessSearch)

	CmdAPIAccessSearch.Flags().StringSliceVar(&searchTypes, "types", []string{}, "A list of key types to search for (e.g. INGEST, USER).")
	utils.LogIfError(CmdAPIAccessSearch.MarkFlagRequired("types"))

	CmdAPIAccessSearch.Flags().IntSliceVar(&searchAccountIDs, "accountIds", []int{}, "A list of account IDs to scope the search to.")
	CmdAPIAccessSearch.Flags().StringSliceVar(&searchIngestTypes, "ingestTypes", []string{}, "A list of ingest key types to scope the search to (e.g. BROWSER, LICENSE).")
	CmdAPIAccessSearch.Flags().IntSliceVar(&searchUserIDs, "userIds", []int{}, "A list of user IDs to scope the search to.")
	CmdAPIAccessSearch.Flags().StringVar(&searchNameContains, "nameContains", "", "Filter keys whose name contains this substring.")
}
