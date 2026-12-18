//go:build unit

package aimonitoring

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const providersPage = `{"actor":{"entityManagement":{"entitySearch":{"nextCursor":"","entities":[
 {"id":"P2","name":"zeta","providerType":"ANTHROPIC","scope":{"id":"1","type":"ACCOUNT"}},
 {"id":"P1","name":"Alpha","providerType":"OPENAI","scope":{"id":"1","type":"ACCOUNT"}},
 {"id":"P3","name":"beta","providerType":"OPENAI","scope":{"id":"1","type":"ACCOUNT"}},
 {"id":"P4","name":"other-account","providerType":"OPENAI","scope":{"id":"2","type":"ACCOUNT"}},
 {"id":"P5","name":"nerd","providerType":"NERD_COMPLETION","scope":{"id":"1","type":"ACCOUNT"}},
 {"id":"P6","name":"untyped","providerType":"","scope":{"id":"1","type":"ACCOUNT"}}]}}}}`

const modelsPage = `{"actor":{"aiMonitoring":{"modelsForProvider":{"models":[
 {"id":"m1","name":"Model One","description":"d","capabilities":[{"key":"vision","value":"true"}],
  "deprecation":{"expired":false,"expirationDate":"2027-01-01"},
  "parameters":[{"key":"temperature","name":"Temperature","type":"NUMBER","required":true,"defaultValue":"1","minValue":0,"maxValue":2}]},
 {"id":"old","name":"Retired","deprecation":{"expired":true}},
 {"id":"","name":"no id"}]}}}}`

type modelsFake struct {
	providerCalls int
	modelTypes    []string
	failModels    bool
}

func (f *modelsFake) fn() playgroundGraphFunc {
	return func(_ context.Context, query string, vars map[string]interface{}, resp interface{}) error {
		if strings.Contains(query, "modelsForProvider") {
			f.modelTypes = append(f.modelTypes, vars["providerType"].(string))
			if f.failModels {
				return errors.New(`Cannot query field "aiMonitoring" on type "Actor"`)
			}

			return json.Unmarshal([]byte(modelsPage), resp)
		}

		f.providerCalls++

		return json.Unmarshal([]byte(providersPage), resp)
	}
}

func TestListPlaygroundProviders(t *testing.T) {
	f := &modelsFake{}
	got, err := listPlaygroundProviders(context.Background(), f.fn(), 1)
	require.NoError(t, err)

	names := []string{}
	for _, p := range got {
		names = append(names, p.Name)
	}

	assert.Equal(t, []string{"Alpha", "beta", "nerd", "zeta"}, names, "this account only, with a type, sorted by name ignoring case")
}

func TestSelectPlaygroundProviders(t *testing.T) {
	all := []playgroundProvider{{"1", "Alpha", "OPENAI"}, {"2", "zeta", "ANTHROPIC"}, {"3", "nerd", "NERD_COMPLETION"}}

	assert.Len(t, selectPlaygroundProviders(all, "", ""), 2, "NERD_COMPLETION is hidden as in the UI")
	assert.Equal(t, "1", selectPlaygroundProviders(all, "alpha", "")[0].ID)
	assert.Equal(t, "2", selectPlaygroundProviders(all, "", "anthropic")[0].ID)
	assert.Empty(t, selectPlaygroundProviders(all, "alpha", "ANTHROPIC"))
	assert.Empty(t, selectPlaygroundProviders(all, "nerd", ""))
}

func TestListModelsForProviderType(t *testing.T) {
	f := &modelsFake{}
	got, err := listModelsForProviderType(context.Background(), f.fn(), "OPENAI")
	require.NoError(t, err)
	require.Len(t, got, 1, "expired models and models without an id are dropped")

	m := got[0]
	assert.Equal(t, "m1", m.ModelID)
	assert.Equal(t, "Model One", m.Name)
	assert.Equal(t, "OPENAI", m.ProviderType)
	assert.Equal(t, "2027-01-01", m.ExpirationDate)
	assert.Equal(t, []playgroundModelKV{{"vision", "true"}}, m.Capabilities)
	require.Len(t, m.Parameters, 1)
	assert.Equal(t, "temperature", m.Parameters[0].Key)
	assert.True(t, m.Parameters[0].Required)
	assert.Equal(t, 2.0, *m.Parameters[0].MaxValue)
	assert.Equal(t, 0.0, *m.Parameters[0].MinValue)
}

func TestListPlaygroundModels_ByTypeSkipsProviders(t *testing.T) {
	f := &modelsFake{}
	got, err := listPlaygroundModels(context.Background(), f.fn(), 1, "", "openai")
	require.NoError(t, err)
	require.Len(t, got, 1)

	assert.Equal(t, 0, f.providerCalls, "the providers are not read")
	assert.Equal(t, []string{"OPENAI"}, f.modelTypes, "the type is sent in upper case")
	assert.Empty(t, got[0].ProviderID)
}

func TestListPlaygroundModels_AllProvidersReadEachTypeOnce(t *testing.T) {
	f := &modelsFake{}
	got, err := listPlaygroundModels(context.Background(), f.fn(), 1, "", "")
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{"OPENAI", "ANTHROPIC"}, f.modelTypes, "two OPENAI providers, one query")
	assert.Len(t, got, 3, "Alpha, beta and zeta each get the model")

	byName := map[string]string{}
	for _, m := range got {
		byName[m.ProviderName] = m.ProviderID
	}

	assert.Equal(t, map[string]string{"Alpha": "P1", "beta": "P3", "zeta": "P2"}, byName)
}

func TestListPlaygroundModels_ByName(t *testing.T) {
	f := &modelsFake{}
	got, err := listPlaygroundModels(context.Background(), f.fn(), 1, "ALPHA", "")
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "P1", got[0].ProviderID)
	assert.Equal(t, []string{"OPENAI"}, f.modelTypes)
}

func TestListPlaygroundModels_NoMatch(t *testing.T) {
	f := &modelsFake{}
	got, err := listPlaygroundModels(context.Background(), f.fn(), 1, "missing", "")
	assert.ErrorIs(t, err, errPlaygroundNoProvider)
	assert.NotNil(t, got)
	assert.Empty(t, f.modelTypes)
}

func TestListPlaygroundModels_ErrorsAreWrapped(t *testing.T) {
	f := &modelsFake{failModels: true}
	_, err := listPlaygroundModels(context.Background(), f.fn(), 1, "", "OPENAI")
	assert.ErrorContains(t, err, "models of provider type OPENAI")
	assert.ErrorContains(t, err, "Cannot query field")
}

func TestExplainModelsError(t *testing.T) {
	t.Run("the provider type and the model list, which a user API key cannot read yet", func(t *testing.T) {
		for _, raw := range []string{
			`failed to read the model providers: Cannot query field "providerType" on type "EntityManagementAiProviderConfigEntity".`,
			`failed to read the models of provider type OPENAI: Cannot query field "aiMonitoring" on type "Actor".`,
		} {
			err := explainModelsError(errors.New(raw))
			require.ErrorIs(t, err, errPlaygroundModelsNotAvailable)
			assert.Contains(t, err.Error(), "isn't available for your API key yet")
			assert.NotContains(t, err.Error(), "Cannot query field", "the raw GraphQL error is not shown")
			assert.Contains(t, err.Error(), "playground run", "it says what still works")
		}
	})

	t.Run("any other error is returned as it is", func(t *testing.T) {
		raw := errors.New("401 unauthorized")
		assert.Same(t, raw, explainModelsError(raw))
	})

	t.Run("no error stays no error", func(t *testing.T) {
		assert.NoError(t, explainModelsError(nil))
	})

	t.Run("a missing provider is not turned into the access message", func(t *testing.T) {
		assert.ErrorIs(t, explainModelsError(errPlaygroundNoProvider), errPlaygroundNoProvider)
	})
}
