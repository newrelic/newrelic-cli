package aimonitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"
)

const (
	// How many of the newest runs are read to find the models used with a provider.
	playgroundPastModelsRuns = 15

	playgroundPastModelsSince = "30 days ago"
)

// playgroundPastModel is a model that was used with a provider in an earlier run, with the
// settings of the newest run that used it.
type playgroundPastModel struct {
	ModelID string
	Params  []playgroundRunKV
}

type playgroundPastConfig struct {
	Variations []struct {
		ProviderID string `json:"providerId"`
		ModelID    string `json:"modelId"`
		// The service stores a variation's settings as "params"; "modelParams" is accepted too, like "config" does.
		Params      json.RawMessage `json:"params"`
		ModelParams json.RawMessage `json:"modelParams"`
	} `json:"variations"`
}

// listPastModelsForProvider returns the models the user used with a provider in their newest runs,
// newest first. It is the fallback when the account's model list cannot be read.
func listPastModelsForProvider(ctx context.Context, nrql playgroundNRQLFunc, userID int64, providerID string) ([]playgroundPastModel, error) {
	candidates, _, err := fetchHistoryPage(ctx, nrql, userID, playgroundPastModelsSince, nil)
	if err != nil {
		return nil, err
	}

	if len(candidates) > playgroundPastModelsRuns {
		candidates = candidates[:playgroundPastModelsRuns]
	}

	seen := map[string]bool{}
	out := []playgroundPastModel{}

	for _, c := range candidates {
		rows, err := nrql(ctx, playgroundHistoryConfigQuery(c.runID, secondsBefore(c.startedAt)))
		if err != nil {
			return nil, fmt.Errorf("failed to read the stored config of run %s: %w", c.runID, err)
		}

		var withBlob []nrdb.NRDBResult

		for _, r := range rows {
			if rowString(r, "blob.id") != "" {
				withBlob = append(withBlob, r)
			}
		}

		if len(withBlob) == 0 {
			continue
		}

		raw, err := decodeBlobRows(withBlob)
		if err != nil {
			continue
		}

		var cfg playgroundPastConfig
		if json.Unmarshal(raw, &cfg) != nil {
			continue
		}

		for _, v := range cfg.Variations {
			if v.ProviderID == providerID && v.ModelID != "" && !seen[v.ModelID] {
				seen[v.ModelID] = true

				raw := v.Params
				if len(bytes.TrimSpace(raw)) == 0 {
					raw = v.ModelParams
				}

				params, err := keyValuesFromRaw(raw, "key", "value")
				if err != nil || len(params) == 0 {
					params = nil
				}

				out = append(out, playgroundPastModel{ModelID: v.ModelID, Params: params})
			}
		}
	}

	return out, nil
}
