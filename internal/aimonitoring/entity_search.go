package aimonitoring

import (
	"context"

	"github.com/newrelic/newrelic-cli/internal/client"
	"github.com/newrelic/newrelic-cli/internal/utils"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

const maxEntitySearchPages = 1000

// entitySearchFunc reads one page of entityManagement.entitySearch. It is a function so that a test can answer
// the pages itself.
type entitySearchFunc func(ctx context.Context, cursor *string, query string) (*aimonitoring.EntityManagementEntitySearchResult, error)

// clientEntitySearch reads one page through newrelic-client-go.
func clientEntitySearch(ctx context.Context, cursor *string, query string) (*aimonitoring.EntityManagementEntitySearchResult, error) {
	return client.NRClient.AIMonitoring.GetEntitySearchWithContext(ctx, cursor, query)
}

// fetchAllEntities pages through entityManagement.entitySearch and returns every entity of type T.
func fetchAllEntities[T aimonitoring.EntityManagementEntityInterface](query string) ([]T, error) {
	return searchAllEntities[T](utils.SignalCtx, clientEntitySearch, query)
}

// searchAllEntities follows the cursor of search until the last page (or maxEntitySearchPages) and returns every
// entity of type T.
func searchAllEntities[T aimonitoring.EntityManagementEntityInterface](ctx context.Context, search entitySearchFunc, query string) ([]T, error) {
	var all []T

	var cursor *string
	for range maxEntitySearchPages {
		result, err := search(ctx, cursor, query)
		if err != nil {
			return nil, err
		}

		for _, e := range result.Entities {
			if entity, ok := e.(T); ok {
				all = append(all, entity)
			}
		}

		if result.NextCursor == "" {
			break
		}
		cursor = &result.NextCursor
	}

	return all, nil
}
