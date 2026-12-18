package aimonitoring

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
	"github.com/newrelic/newrelic-client-go/v2/pkg/entities"

	"github.com/newrelic/newrelic-cli/internal/client"
)

const (
	playgroundEvaluatorManaged = "managed"
	playgroundEvaluatorCustom  = "custom"

	playgroundEvaluatorAvailable  = "available"
	playgroundEvaluatorComingSoon = "coming soon"
)

// playgroundComingSoonEvaluators are shown greyed out, as "coming soon", by the
// playground UI: the account config enables them, but their metrics are not
// wired up on the results side yet. Same list as DISABLED_MANAGED_EVALUATOR_TYPES
// in the UI (nerdlets/home/data/evaluators.ts). Remove a type when the UI does.
var playgroundComingSoonEvaluators = map[string]bool{
	"FAITHFULNESS":         true,
	"CONTEXTUAL_RELEVANCY": true,
}

// playgroundSkippedEvaluators are never offered: the service drops them from a run without a word (its
// skippedEvaluators setting) and the playground UI hides them (SKIPPED_MANAGED_EVALUATOR_TYPES in
// nerdlets/home/data/evaluators.ts). A type that is skipped is left out here for the same reason.
var playgroundSkippedEvaluators = map[string]bool{
	"TOPIC_CONTROL": true,
}

// playgroundEvaluator is one evaluator a playground run can use.
// Managed evaluators have ids like TOXICITY; custom ones have entity ids.
//
// Status is only set for managed evaluators: "available", or "coming soon" for
// the ones the playground UI greys out. It is left out for custom evaluators,
// because an API key cannot tell a finished one from one that is still being set up.
type playgroundEvaluator struct {
	ID     string `json:"id" yaml:"id"`
	Name   string `json:"name" yaml:"name"`
	Type   string `json:"type" yaml:"type"`
	Status string `json:"status,omitempty" yaml:"status,omitempty"`
}

// playgroundEvaluatorAPI is what the evaluator lists read from New Relic. The real one calls newrelic-client-go;
// a test answers it itself.
type playgroundEvaluatorAPI interface {
	// ManagedConfigGUID returns the GUID of the account's AI_EVALUATION_CONFIG entity, or "" when it has none.
	ManagedConfigGUID(ctx context.Context, accountID int) (string, error)
	// ManagedConfig reads that entity.
	ManagedConfig(ctx context.Context, guid string) (*aimonitoring.EntityManagementAiEvaluationConfigEntity, error)
	// CustomEvaluators returns the custom evaluations of every account the API key can see.
	CustomEvaluators(ctx context.Context) ([]*aimonitoring.EntityManagementCustomEvaluationEntity, error)
}

// clientEvaluatorAPI is the playgroundEvaluatorAPI that calls newrelic-client-go.
type clientEvaluatorAPI struct{}

// The account's AI_EVALUATION_CONFIG entity is found with the classic entity search, which can filter by account.
func playgroundManagedSearchQuery(accountID int) string {
	return fmt.Sprintf("domain = 'NGEP' AND type = 'AI_EVALUATION_CONFIG' AND accountId = '%d'", accountID)
}

// Custom evaluators cannot be filtered by account in the query: all pages are read and filtered by scope.
const playgroundCustomEvaluatorsSearchQuery = "type = 'CUSTOM_EVALUATION'"

func (clientEvaluatorAPI) ManagedConfigGUID(ctx context.Context, accountID int) (string, error) {
	result, err := client.NRClient.Entities.GetEntitySearchByQueryWithContext(
		ctx,
		entities.EntitySearchOptions{},
		playgroundManagedSearchQuery(accountID),
		[]entities.EntitySearchSortCriteria{},
	)
	if err != nil {
		return "", err
	}

	if result == nil || len(result.Results.Entities) == 0 {
		return "", nil
	}

	return string(result.Results.Entities[0].GetGUID()), nil
}

func (clientEvaluatorAPI) ManagedConfig(ctx context.Context, guid string) (*aimonitoring.EntityManagementAiEvaluationConfigEntity, error) {
	entity, err := client.NRClient.AIMonitoring.GetEntityWithContext(ctx, guid)
	if err != nil {
		return nil, err
	}

	if entity == nil || *entity == nil {
		return nil, nil
	}

	config, ok := (*entity).(*aimonitoring.EntityManagementAiEvaluationConfigEntity)
	if !ok {
		return nil, fmt.Errorf("entity %s is not an evaluation config (it is a %T)", guid, *entity)
	}

	return config, nil
}

func (clientEvaluatorAPI) CustomEvaluators(ctx context.Context) ([]*aimonitoring.EntityManagementCustomEvaluationEntity, error) {
	return searchAllEntities[*aimonitoring.EntityManagementCustomEvaluationEntity](ctx, clientEntitySearch, playgroundCustomEvaluatorsSearchQuery)
}

// ---------------------------------------------------------------------------
// Reading the two lists
// ---------------------------------------------------------------------------

// listManagedPlaygroundEvaluators reads the managed evaluators of the account.
//
// Every evaluation of the account's config is listed, whatever its `enabled` flag says (and a missing flag
// counts the same): the playground page lists them all, and the service runs a requested one without looking at
// the flag. Only the types the page hides (playgroundSkippedEvaluators) are left out.
func listManagedPlaygroundEvaluators(ctx context.Context, api playgroundEvaluatorAPI, accountID int) ([]playgroundEvaluator, error) {
	guid, err := api.ManagedConfigGUID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to look up the managed evaluators config: %w", err)
	}

	if guid == "" {
		return []playgroundEvaluator{}, nil
	}

	config, err := api.ManagedConfig(ctx, guid)
	if err != nil {
		return nil, fmt.Errorf("failed to read the managed evaluators: %w", err)
	}

	out := []playgroundEvaluator{}

	if config == nil {
		return out, nil
	}

	seen := map[string]bool{}

	for _, e := range config.ManagedEvaluationsEntity.Evaluations {
		id := strings.TrimSpace(string(e.EvaluationType))
		key := strings.ToUpper(id)

		if id == "" || seen[key] || playgroundSkippedEvaluators[key] {
			continue
		}
		seen[key] = true
		status := playgroundEvaluatorAvailable
		if playgroundComingSoonEvaluators[key] {
			status = playgroundEvaluatorComingSoon
		}
		out = append(out, playgroundEvaluator{ID: id, Name: playgroundEvaluatorLabel(id), Type: playgroundEvaluatorManaged, Status: status})
	}

	return out, nil
}

// listCustomPlaygroundEvaluators reads the custom evaluators that belong to the account.
func listCustomPlaygroundEvaluators(ctx context.Context, api playgroundEvaluatorAPI, accountID int) ([]playgroundEvaluator, error) {
	all, err := api.CustomEvaluators(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read the custom evaluators: %w", err)
	}

	accountScope := strconv.Itoa(accountID)
	out := []playgroundEvaluator{}
	seen := map[string]bool{}

	for _, e := range all {
		if e == nil || e.ID == "" || seen[e.ID] || e.Scope.Type != aimonitoring.EntityManagementEntityScopeTypes.ACCOUNT || e.Scope.ID != accountScope {
			continue
		}
		seen[e.ID] = true
		out = append(out, playgroundEvaluator{ID: e.ID, Name: e.Name, Type: playgroundEvaluatorCustom})
	}

	return out, nil
}

// listPlaygroundEvaluators returns the managed evaluators followed by the custom ones, each sorted by name.
func listPlaygroundEvaluators(ctx context.Context, api playgroundEvaluatorAPI, accountID int) ([]playgroundEvaluator, error) {
	managed, err := listManagedPlaygroundEvaluators(ctx, api, accountID)
	if err != nil {
		return nil, err
	}

	custom, err := listCustomPlaygroundEvaluators(ctx, api, accountID)
	if err != nil {
		return nil, err
	}

	sortEvaluators := func(list []playgroundEvaluator) {
		sort.SliceStable(list, func(i, j int) bool {
			a, b := strings.ToLower(list[i].Name), strings.ToLower(list[j].Name)
			if a != b {
				return a < b
			}

			return list[i].ID < list[j].ID
		})
	}
	sortEvaluators(managed)
	sortEvaluators(custom)

	return append(managed, custom...), nil
}
