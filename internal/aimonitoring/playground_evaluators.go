package aimonitoring

import (
	"context"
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

	return append(managed, custom...), nil
}
