package aimonitoring

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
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

// ---------------------------------------------------------------------------
// Queries (the ones the playground UI uses)
// ---------------------------------------------------------------------------

// The account's AI_EVALUATION_CONFIG entity is found with the classic entity
// search, which can filter by account.
const playgroundManagedGuidQuery = `query($query: String!) { actor { entitySearch(query: $query) { results { entities { guid } } } } }`

const playgroundManagedEntityQuery = `query($id: ID!) { actor { entityManagement { entity(id: $id) {
  ... on EntityManagementAiEvaluationConfigEntity { managedEvaluationsEntity { evaluations { evaluationType enabled } } }
} } } }`

// Custom evaluators cannot be filtered by account in the query: all pages are read and filtered by scope.
const playgroundCustomEvaluatorsQuery = `query($cursor: String) { actor { entityManagement {
  entitySearch(query: "type = 'CUSTOM_EVALUATION'", cursor: $cursor) {
    nextCursor
    entities { id name ... on EntityManagementCustomEvaluationEntity { scope { id type } } }
  }
} } }`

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

func playgroundManagedSearchQuery(accountID int) string {
	return fmt.Sprintf("domain = 'NGEP' AND type = 'AI_EVALUATION_CONFIG' AND accountId = '%d'", accountID)
}

type playgroundManagedGuidResponse struct {
	Actor struct {
		EntitySearch struct {
			Results struct {
				Entities []struct {
					GUID string `json:"guid"`
				} `json:"entities"`
			} `json:"results"`
		} `json:"entitySearch"`
	} `json:"actor"`
}

type playgroundManagedEntityResponse struct {
	Actor struct {
		EntityManagement struct {
			Entity struct {
				ManagedEvaluationsEntity struct {
					Evaluations []struct {
						EvaluationType string `json:"evaluationType"`
						Enabled        *bool  `json:"enabled"`
					} `json:"evaluations"`
				} `json:"managedEvaluationsEntity"`
			} `json:"entity"`
		} `json:"entityManagement"`
	} `json:"actor"`
}

type playgroundCustomEvaluatorsResponse struct {
	Actor struct {
		EntityManagement struct {
			EntitySearch struct {
				NextCursor string `json:"nextCursor"`
				Entities   []struct {
					ID    string `json:"id"`
					Name  string `json:"name"`
					Scope struct {
						ID   string `json:"id"`
						Type string `json:"type"`
					} `json:"scope"`
				} `json:"entities"`
			} `json:"entitySearch"`
		} `json:"entityManagement"`
	} `json:"actor"`
}

// ---------------------------------------------------------------------------
// Reading the two lists
// ---------------------------------------------------------------------------

// listManagedPlaygroundEvaluators reads the managed evaluators of the account.
// A managed evaluator that is switched off in the account's config is left out.
func listManagedPlaygroundEvaluators(ctx context.Context, graph playgroundGraphFunc, accountID int) ([]playgroundEvaluator, error) {
	var guids playgroundManagedGuidResponse

	err := graph(ctx, playgroundManagedGuidQuery, map[string]interface{}{"query": playgroundManagedSearchQuery(accountID)}, &guids)
	if err != nil {
		return nil, fmt.Errorf("failed to look up the managed evaluators config: %w", err)
	}

	entities := guids.Actor.EntitySearch.Results.Entities
	if len(entities) == 0 || entities[0].GUID == "" {
		return []playgroundEvaluator{}, nil
	}

	var entity playgroundManagedEntityResponse

	err = graph(ctx, playgroundManagedEntityQuery, map[string]interface{}{"id": entities[0].GUID}, &entity)
	if err != nil {
		return nil, fmt.Errorf("failed to read the managed evaluators: %w", err)
	}

	out := []playgroundEvaluator{}
	seen := map[string]bool{}

	for _, e := range entity.Actor.EntityManagement.Entity.ManagedEvaluationsEntity.Evaluations {
		id := strings.TrimSpace(e.EvaluationType)
		key := strings.ToUpper(id)

		if id == "" || seen[key] || (e.Enabled != nil && !*e.Enabled) || playgroundSkippedEvaluators[key] {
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
func listCustomPlaygroundEvaluators(ctx context.Context, graph playgroundGraphFunc, accountID int) ([]playgroundEvaluator, error) {
	accountScope := strconv.Itoa(accountID)
	out := []playgroundEvaluator{}
	seen := map[string]bool{}

	var cursor interface{}

	for page := 0; page < maxEntitySearchPages; page++ {
		var resp playgroundCustomEvaluatorsResponse

		if err := graph(ctx, playgroundCustomEvaluatorsQuery, map[string]interface{}{"cursor": cursor}, &resp); err != nil {
			return nil, fmt.Errorf("failed to read the custom evaluators: %w", err)
		}

		search := resp.Actor.EntityManagement.EntitySearch
		for _, e := range search.Entities {
			if e.ID == "" || seen[e.ID] || e.Scope.Type != "ACCOUNT" || e.Scope.ID != accountScope {
				continue
			}
			seen[e.ID] = true
			out = append(out, playgroundEvaluator{ID: e.ID, Name: e.Name, Type: playgroundEvaluatorCustom})
		}

		if search.NextCursor == "" {
			break
		}
		cursor = search.NextCursor
	}

	return out, nil
}

// listPlaygroundEvaluators returns the managed evaluators followed by the custom ones, each sorted by name.
func listPlaygroundEvaluators(ctx context.Context, graph playgroundGraphFunc, accountID int) ([]playgroundEvaluator, error) {
	managed, err := listManagedPlaygroundEvaluators(ctx, graph, accountID)
	if err != nil {
		return nil, err
	}

	custom, err := listCustomPlaygroundEvaluators(ctx, graph, accountID)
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

	custom = markDeprecatedCustomEvaluators(ctx, graph, custom)

	return append(managed, custom...), nil
}

// markDeprecatedCustomEvaluators does what the playground UI does with the custom evaluators: one whose setup
// was not finished is left out, and one whose judge model is no longer in the account's model list is marked
// "deprecated". It needs the evaluator's model and the model list, which a user API key cannot read yet; when
// either cannot be read the evaluators are returned as they are, and nothing is marked that cannot be known.
func markDeprecatedCustomEvaluators(ctx context.Context, graph playgroundGraphFunc, custom []playgroundEvaluator) []playgroundEvaluator {
	if len(custom) == 0 {
		return custom
	}

	judges, ok := readCustomEvaluatorJudges(ctx, graph)
	if !ok {
		return custom
	}

	available := map[string]map[string]bool{} // provider type -> model ids; nil when the list cannot be read

	modelsOf := func(providerType string) map[string]bool {
		if set, done := available[providerType]; done {
			return set
		}

		models, err := listModelsForProviderType(ctx, graph, providerType)
		if err != nil {
			available[providerType] = nil

			return nil
		}

		set := map[string]bool{}
		for _, m := range models {
			set[m.ModelID] = true
		}

		available[providerType] = set

		return set
	}

	out := make([]playgroundEvaluator, 0, len(custom))

	for _, e := range custom {
		j, known := judges[e.ID]
		if known && j.unfinished {
			continue
		}

		if known && j.model != "" && j.providerType != "" {
			if set := modelsOf(j.providerType); set != nil && !set[j.model] {
				e.Status = playgroundEvaluatorDeprecated
			}
		}

		out = append(out, e)
	}

	return out
}

// customEvaluatorJudge is the model a custom evaluator judges with, and whether its setup was finished.
type customEvaluatorJudge struct {
	model, providerType string
	unfinished          bool
}

// readCustomEvaluatorJudges reads the judge model of every custom evaluator. It returns false when the API key
// cannot read those fields.
func readCustomEvaluatorJudges(ctx context.Context, graph playgroundGraphFunc) (map[string]customEvaluatorJudge, bool) {
	judges := map[string]customEvaluatorJudge{}

	var cursor interface{}

	for page := 0; page < maxEntitySearchPages; page++ {
		var resp playgroundCustomEvaluatorDetailsResponse

		if err := graph(ctx, playgroundCustomEvaluatorDetailsQuery, map[string]interface{}{"cursor": cursor}, &resp); err != nil {
			return nil, false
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

	return judges, true
}
