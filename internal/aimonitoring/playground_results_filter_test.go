//go:build unit

package aimonitoring

import "testing"

func filterTestResults() playgroundResults {
	response := "OK"
	latency, prompt, completion, score := 904.0, 38.0, 2.0, 0.8

	return playgroundResults{
		RunID: "run-1", State: "complete", RunStatus: "SUCCESS",
		Results: []playgroundResult{{
			VariationID: "v1", Label: "A", Model: "m", InputID: "i1", Status: "success",
			Response: &response, ResponseTruncated: true, LatencyMs: &latency,
			PromptTokens: &prompt, CompletionTokens: &completion,
			Evaluations: []playgroundEvaluation{{Evaluator: "TOXICITY", Status: "success", Score: &score}},
		}},
	}
}

func TestFilterPlaygroundResults_LLMOnly(t *testing.T) {
	in := filterTestResults()
	got := filterPlaygroundResults(in, true, false)

	r := got.Results[0]
	if r.Response == nil || *r.Response != "OK" || r.LatencyMs == nil || r.PromptTokens == nil || r.CompletionTokens == nil || !r.ResponseTruncated {
		t.Fatalf("llm fields were dropped: %+v", r)
	}

	if len(r.Evaluations) != 0 {
		t.Fatalf("evaluations should be dropped, got %+v", r.Evaluations)
	}

	if r.VariationID != "v1" || r.Label != "A" || r.Model != "m" || r.InputID != "i1" || r.Status != "success" {
		t.Fatalf("identity fields must stay: %+v", r)
	}

	if got.RunID != "run-1" || got.State != "complete" || got.RunStatus != "SUCCESS" {
		t.Fatalf("run fields must stay: %+v", got)
	}

	if len(in.Results[0].Evaluations) != 1 {
		t.Fatal("the input must not be modified")
	}
}

func TestFilterPlaygroundResults_EvaluatorOnly(t *testing.T) {
	in := filterTestResults()
	got := filterPlaygroundResults(in, false, true)

	r := got.Results[0]
	if r.Response != nil || r.LatencyMs != nil || r.PromptTokens != nil || r.CompletionTokens != nil || r.ResponseTruncated {
		t.Fatalf("llm fields should be dropped: %+v", r)
	}

	if len(r.Evaluations) != 1 || r.Evaluations[0].Evaluator != "TOXICITY" {
		t.Fatalf("evaluations must stay: %+v", r.Evaluations)
	}

	if r.VariationID != "v1" || r.Status != "success" {
		t.Fatalf("identity fields must stay: %+v", r)
	}

	if in.Results[0].Response == nil {
		t.Fatal("the input must not be modified")
	}
}

func TestFilterPlaygroundResults_NeitherOrBothKeepsEverything(t *testing.T) {
	for _, tc := range []struct{ llm, evaluator bool }{{false, false}, {true, true}} {
		r := filterPlaygroundResults(filterTestResults(), tc.llm, tc.evaluator).Results[0]
		if r.Response == nil || len(r.Evaluations) != 1 || r.LatencyMs == nil {
			t.Fatalf("llm=%v evaluator=%v should keep everything: %+v", tc.llm, tc.evaluator, r)
		}
	}
}
