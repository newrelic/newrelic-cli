package aimonitoring

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// playgroundDisabledProviderTypes are hidden by the playground UI until they are supported
// (DISABLED_PROVIDER_TYPES in nerdlets/home/utils/nerdGraphClient.ts). Remove a type when the UI does.
var playgroundDisabledProviderTypes = map[string]bool{"NERD_COMPLETION": true}

// ---------------------------------------------------------------------------
// Output
// ---------------------------------------------------------------------------

type playgroundModel struct {
	ProviderID     string                     `json:"providerId,omitempty" yaml:"providerId,omitempty"`
	ProviderName   string                     `json:"providerName,omitempty" yaml:"providerName,omitempty"`
	ProviderType   string                     `json:"providerType" yaml:"providerType"`
	ModelID        string                     `json:"modelId" yaml:"modelId"`
	Name           string                     `json:"name" yaml:"name"`
	Description    string                     `json:"description,omitempty" yaml:"description,omitempty"`
	ExpirationDate string                     `json:"expirationDate,omitempty" yaml:"expirationDate,omitempty"`
	Capabilities   []playgroundModelKV        `json:"capabilities,omitempty" yaml:"capabilities,omitempty"`
	Parameters     []playgroundModelParameter `json:"parameters,omitempty" yaml:"parameters,omitempty"`
}

type playgroundModelKV struct {
	Key   string `json:"key" yaml:"key"`
	Value string `json:"value" yaml:"value"`
}

type playgroundModelParameter struct {
	Key           string   `json:"key" yaml:"key"`
	Name          string   `json:"name,omitempty" yaml:"name,omitempty"`
	Description   string   `json:"description,omitempty" yaml:"description,omitempty"`
	Type          string   `json:"type,omitempty" yaml:"type,omitempty"`
	Required      bool     `json:"required,omitempty" yaml:"required,omitempty"`
	DefaultValue  string   `json:"defaultValue,omitempty" yaml:"defaultValue,omitempty"`
	MinValue      *float64 `json:"minValue,omitempty" yaml:"minValue,omitempty"`
	MaxValue      *float64 `json:"maxValue,omitempty" yaml:"maxValue,omitempty"`
	AllowedValues []string `json:"allowedValues,omitempty" yaml:"allowedValues,omitempty"`
}

type playgroundProvider struct {
	ID   string
	Name string
	Type string
}

// ---------------------------------------------------------------------------
// Queries (the ones the playground UI uses)
// ---------------------------------------------------------------------------

// Provider configs cannot be filtered by account in the query: all pages are read and filtered by scope.
const playgroundProvidersQuery = `query($cursor: String) { actor { entityManagement {
  entitySearch(query: "type = 'AI_PROVIDER_CONFIG'", cursor: $cursor) {
    nextCursor
    entities { id name ... on EntityManagementAiProviderConfigEntity { providerType scope { id type } } }
  }
} } }`

const playgroundModelsQuery = `query($providerType: String!) { actor { aiMonitoring {
  modelsForProvider(providerType: $providerType) {
    models {
      id name description
      capabilities { key value }
      deprecation { expired expirationDate }
      parameters { key name description type required defaultValue minValue maxValue allowedValues }
    }
  }
} } }`

// The same listing without providerType, which customer API keys cannot read yet:
// enough to find a saved provider by its name.
const playgroundProviderNamesQuery = `query($cursor: String) { actor { entityManagement {
  entitySearch(query: "type = 'AI_PROVIDER_CONFIG'", cursor: $cursor) {
    nextCursor
    entities { id name ... on EntityManagementAiProviderConfigEntity { scope { id type } } }
  }
} } }`

type playgroundProvidersResponse struct {
	Actor struct {
		EntityManagement struct {
			EntitySearch struct {
				NextCursor string `json:"nextCursor"`
				Entities   []struct {
					ID           string `json:"id"`
					Name         string `json:"name"`
					ProviderType string `json:"providerType"`
					Scope        struct {
						ID   string `json:"id"`
						Type string `json:"type"`
					} `json:"scope"`
				} `json:"entities"`
			} `json:"entitySearch"`
		} `json:"entityManagement"`
	} `json:"actor"`
}

type playgroundModelsResponse struct {
	Actor struct {
		AiMonitoring struct {
			ModelsForProvider struct {
				Models []struct {
					ID           string `json:"id"`
					Name         string `json:"name"`
					Description  string `json:"description"`
					Capabilities []struct {
						Key   string `json:"key"`
						Value string `json:"value"`
					} `json:"capabilities"`
					Deprecation struct {
						Expired        bool   `json:"expired"`
						ExpirationDate string `json:"expirationDate"`
					} `json:"deprecation"`
					Parameters []struct {
						Key           string   `json:"key"`
						Name          string   `json:"name"`
						Description   string   `json:"description"`
						Type          string   `json:"type"`
						Required      bool     `json:"required"`
						DefaultValue  string   `json:"defaultValue"`
						MinValue      *float64 `json:"minValue"`
						MaxValue      *float64 `json:"maxValue"`
						AllowedValues []string `json:"allowedValues"`
					} `json:"parameters"`
				} `json:"models"`
			} `json:"modelsForProvider"`
		} `json:"aiMonitoring"`
	} `json:"actor"`
}

// ---------------------------------------------------------------------------
// Reading providers and models
// ---------------------------------------------------------------------------

// listPlaygroundProviders returns the model providers configured in the account, sorted by name.
func listPlaygroundProviders(ctx context.Context, graph playgroundGraphFunc, accountID int) ([]playgroundProvider, error) {
	return readPlaygroundProviders(ctx, graph, accountID, playgroundProvidersQuery, true)
}

// listPlaygroundProviderNames returns the account's providers with their id and name, but no type.
func listPlaygroundProviderNames(ctx context.Context, graph playgroundGraphFunc, accountID int) ([]playgroundProvider, error) {
	return readPlaygroundProviders(ctx, graph, accountID, playgroundProviderNamesQuery, false)
}

func readPlaygroundProviders(ctx context.Context, graph playgroundGraphFunc, accountID int, query string, needType bool) ([]playgroundProvider, error) {
	scopeID := fmt.Sprintf("%d", accountID)
	out := []playgroundProvider{}
	seen := map[string]bool{}

	var cursor interface{}

	for page := 0; page < maxEntitySearchPages; page++ {
		var resp playgroundProvidersResponse

		if err := graph(ctx, query, map[string]interface{}{"cursor": cursor}, &resp); err != nil {
			return nil, fmt.Errorf("failed to read the model providers: %w", err)
		}

		search := resp.Actor.EntityManagement.EntitySearch
		for _, e := range search.Entities {
			if e.ID == "" || seen[e.ID] || e.Scope.Type != "ACCOUNT" || e.Scope.ID != scopeID || (needType && e.ProviderType == "") {
				continue
			}

			seen[e.ID] = true
			out = append(out, playgroundProvider{ID: e.ID, Name: e.Name, Type: e.ProviderType})
		}

		if search.NextCursor == "" {
			break
		}

		cursor = search.NextCursor
	}

	sort.SliceStable(out, func(i, j int) bool {
		a, b := strings.ToLower(out[i].Name), strings.ToLower(out[j].Name)
		if a != b {
			return a < b
		}

		return out[i].ID < out[j].ID
	})

	return out, nil
}

// selectPlaygroundProviders keeps the providers that match the name and type (case-insensitive; empty matches all)
// and drops the types the playground UI hides.
func selectPlaygroundProviders(all []playgroundProvider, name, providerType string) []playgroundProvider {
	out := []playgroundProvider{}

	for _, p := range all {
		if playgroundDisabledProviderTypes[strings.ToUpper(p.Type)] {
			continue
		}

		if name != "" && !strings.EqualFold(p.Name, name) {
			continue
		}

		if providerType != "" && !strings.EqualFold(p.Type, providerType) {
			continue
		}

		out = append(out, p)
	}

	return out
}

// listModelsForProviderType returns the models of a provider type that can still be used.
// A model that has passed its expiration date is left out, as the playground UI does.
func listModelsForProviderType(ctx context.Context, graph playgroundGraphFunc, providerType string) ([]playgroundModel, error) {
	var resp playgroundModelsResponse

	if err := graph(ctx, playgroundModelsQuery, map[string]interface{}{"providerType": providerType}, &resp); err != nil {
		return nil, fmt.Errorf("failed to read the models of provider type %s: %w", providerType, err)
	}

	out := []playgroundModel{}

	for _, m := range resp.Actor.AiMonitoring.ModelsForProvider.Models {
		if m.ID == "" || m.Deprecation.Expired {
			continue
		}

		model := playgroundModel{
			ProviderType:   providerType,
			ModelID:        m.ID,
			Name:           m.Name,
			Description:    m.Description,
			ExpirationDate: m.Deprecation.ExpirationDate,
		}

		for _, c := range m.Capabilities {
			model.Capabilities = append(model.Capabilities, playgroundModelKV{Key: c.Key, Value: c.Value})
		}

		for _, p := range m.Parameters {
			model.Parameters = append(model.Parameters, playgroundModelParameter{
				Key: p.Key, Name: p.Name, Description: p.Description, Type: p.Type, Required: p.Required,
				DefaultValue: p.DefaultValue, MinValue: p.MinValue, MaxValue: p.MaxValue, AllowedValues: p.AllowedValues,
			})
		}

		out = append(out, model)
	}

	return out, nil
}

// listPlaygroundModels lists the models of the account's providers.
//
// With only a provider type the providers are not read at all, so the entries
// have no provider id or name. Otherwise the providers of the account are read,
// filtered by name and type, and the models of each one are listed with the
// provider they belong to (the provider id is what a run's variation needs).
// Provider types shared by several providers are read once.
func listPlaygroundModels(ctx context.Context, graph playgroundGraphFunc, accountID int, providerName, providerType string) ([]playgroundModel, error) {
	if providerName == "" && providerType != "" {
		return listModelsForProviderType(ctx, graph, strings.ToUpper(providerType))
	}

	all, err := listPlaygroundProviders(ctx, graph, accountID)
	if err != nil {
		return nil, err
	}

	providers := selectPlaygroundProviders(all, providerName, providerType)
	if len(providers) == 0 {
		return []playgroundModel{}, errPlaygroundNoProvider
	}

	byType := map[string][]playgroundModel{}
	out := []playgroundModel{}

	for _, p := range providers {
		models, ok := byType[p.Type]
		if !ok {
			models, err = listModelsForProviderType(ctx, graph, p.Type)
			if err != nil {
				return nil, err
			}

			byType[p.Type] = models
		}

		for _, m := range models {
			m.ProviderID, m.ProviderName = p.ID, p.Name
			out = append(out, m)
		}
	}

	return out, nil
}

var errPlaygroundNoProvider = errors.New("no model provider matches: check --provider-name and --provider-type, or add a provider in the playground")
