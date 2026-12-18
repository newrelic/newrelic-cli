package aimonitoring

import (
	"context"
	"encoding/json"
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
	playgroundEvaluatorDeprecated = "deprecated"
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
// Status is "available", or "coming soon" for the managed ones the playground UI greys out. A custom
// evaluator has "deprecated" when its judge model is no longer available, as the UI shows it greyed
// out, and no status otherwise. The custom ones are only checked when the API key can read the
// evaluator's model and the model list (it cannot yet): until then none is marked.
type playgroundEvaluator struct {
	ID     string `json:"id" yaml:"id"`
	Name   string `json:"name" yaml:"name"`
	Type   string `json:"type" yaml:"type"`
	Status string `json:"status,omitempty" yaml:"status,omitempty"`
}

// playgroundGraphFunc runs one NerdGraph query and decodes its data into resp.
type playgroundGraphFunc func(ctx context.Context, query string, variables map[string]interface{}, resp interface{}) error

// What the playground UI reads to tell whether a custom evaluator can still run: the model it was set up with
// and whether its setup was finished. A user API key cannot read these fields yet.
const playgroundCustomEvaluatorDetailsQuery = `query($cursor: String) { actor { entityManagement {
  entitySearch(query: "type = 'CUSTOM_EVALUATION'", cursor: $cursor) {
    nextCursor
    entities { id ... on EntityManagementCustomEvaluationEntity {
      lastCompletedStep modelConfig { model } providerConfig { providerType }
    } }
  }
} } }`

type playgroundCustomEvaluatorDetailsResponse struct {
	Actor struct {
		EntityManagement struct {
			EntitySearch struct {
				NextCursor string `json:"nextCursor"`
				Entities   []struct {
					ID                string          `json:"id"`
					LastCompletedStep json.RawMessage `json:"lastCompletedStep"`
					ModelConfig       *struct {
						Model string `json:"model"`
					} `json:"modelConfig"`
					ProviderConfig *struct {
						ProviderType string `json:"providerType"`
					} `json:"providerConfig"`
				} `json:"entities"`
			} `json:"entitySearch"`
		} `json:"entityManagement"`
	} `json:"actor"`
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
	// CustomEvaluatorJudges reads the model each custom evaluator judges with and whether its setup was finished.
	// ok is false, with no error, when the API key cannot read those fields (it cannot yet); any other failure is
	// an error.
	CustomEvaluatorJudges(ctx context.Context) (judges map[string]customEvaluatorJudge, ok bool, err error)
	// ModelIDs returns the ids of the models of a provider type that can still be used. It is nil, with no error,
	// when the API key cannot read the model list (it cannot yet); any other failure is an error.
	ModelIDs(ctx context.Context, providerType string) (map[string]bool, error)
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

// playgroundClientGraph runs a NerdGraph query through newrelic-client-go. It is only used for the fields the
// client leaves out on purpose because a customer API key cannot read them yet.
func playgroundClientGraph(ctx context.Context, query string, variables map[string]interface{}, resp interface{}) error {
	return client.NRClient.NerdGraph.QueryWithResponseAndContext(ctx, query, variables, resp)
}

func (clientEvaluatorAPI) CustomEvaluatorJudges(ctx context.Context) (map[string]customEvaluatorJudge, bool, error) {
	return readCustomEvaluatorJudges(ctx, playgroundClientGraph)
}

func (clientEvaluatorAPI) ModelIDs(ctx context.Context, providerType string) (map[string]bool, error) {
	models, err := listModelsForProviderType(ctx, playgroundClientGraph, providerType)
	if err != nil {
		if isFieldNotReadableError(err) {
			return nil, nil
		}

		return nil, err
	}

	set := map[string]bool{}
	for _, m := range models {
		set[m.ModelID] = true
	}

	return set, nil
}

// isFieldNotReadableError says whether NerdGraph refused a query only because the API key cannot see a field
// ("Cannot query field ..."). That is the one failure the evaluator and model reads are allowed to skip: every
// other error is a real problem and is reported.
func isFieldNotReadableError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Cannot query field")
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

	custom, err = markDeprecatedCustomEvaluators(ctx, api, custom)
	if err != nil {
		return nil, err
	}

	return append(managed, custom...), nil
}

// markDeprecatedCustomEvaluators does what the playground UI does with the custom evaluators: one whose setup
// was not finished is left out, and one whose judge model is no longer in the account's model list is marked
// "deprecated". It needs the evaluator's model and the model list, which a user API key cannot read yet. When the
// key cannot read them ("Cannot query field") the evaluators are returned as they are, and nothing is marked that
// cannot be known; any other failure is returned as an error.
func markDeprecatedCustomEvaluators(ctx context.Context, api playgroundEvaluatorAPI, custom []playgroundEvaluator) ([]playgroundEvaluator, error) {
	if len(custom) == 0 {
		return custom, nil
	}

	judges, ok, err := api.CustomEvaluatorJudges(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to read the models of the custom evaluators: %w", err)
	}

	if !ok {
		return custom, nil
	}

	available := map[string]map[string]bool{} // provider type -> model ids; nil when the list cannot be read

	modelsOf := func(providerType string) (map[string]bool, error) {
		if set, done := available[providerType]; done {
			return set, nil
		}

		set, err := api.ModelIDs(ctx, providerType)
		if err != nil {
			return nil, fmt.Errorf("failed to read the models of provider type %s: %w", providerType, err)
		}

		available[providerType] = set

		return set, nil
	}

	out := make([]playgroundEvaluator, 0, len(custom))

	for _, e := range custom {
		j, known := judges[e.ID]
		if known && j.unfinished {
			continue
		}

		if known && j.model != "" && j.providerType != "" {
			set, err := modelsOf(j.providerType)
			if err != nil {
				return nil, err
			}

			if set != nil && !set[j.model] {
				e.Status = playgroundEvaluatorDeprecated
			}
		}

		out = append(out, e)
	}

	return out, nil
}

// customEvaluatorJudge is the model a custom evaluator judges with, and whether its setup was finished.
type customEvaluatorJudge struct {
	model, providerType string
	unfinished          bool
}

// readCustomEvaluatorJudges reads the judge model of every custom evaluator. ok is false, with no error, when the
// API key cannot read those fields; any other failure is an error.
func readCustomEvaluatorJudges(ctx context.Context, graph playgroundGraphFunc) (map[string]customEvaluatorJudge, bool, error) {
	judges := map[string]customEvaluatorJudge{}

	var cursor interface{}

	for page := 0; page < maxEntitySearchPages; page++ {
		var resp playgroundCustomEvaluatorDetailsResponse

		if err := graph(ctx, playgroundCustomEvaluatorDetailsQuery, map[string]interface{}{"cursor": cursor}, &resp); err != nil {
			if isFieldNotReadableError(err) {
				return nil, false, nil
			}

			return nil, false, err
		}

		search := resp.Actor.EntityManagement.EntitySearch

		for _, e := range search.Entities {
			j := customEvaluatorJudge{}

			if step := strings.TrimSpace(string(e.LastCompletedStep)); step != "" && step != "null" {
				j.unfinished = true
			}

			if e.ModelConfig != nil {
				j.model = e.ModelConfig.Model
			}

			if e.ProviderConfig != nil {
				j.providerType = e.ProviderConfig.ProviderType
			}

			judges[e.ID] = j
		}

		if search.NextCursor == "" {
			break
		}

		cursor = search.NextCursor
	}

	return judges, true, nil
}
