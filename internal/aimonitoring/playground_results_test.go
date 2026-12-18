//go:build unit

package aimonitoring

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
)

func gzipB64(t *testing.T, s string) string {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, err := zw.Write([]byte(s))
	require.NoError(t, err)
	require.NoError(t, zw.Close())

	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func blobRow(id, encoding string, bundle int, chunks ...string) nrdb.NRDBResult {
	r := nrdb.NRDBResult{"blob.id": id, "contentEncoding": encoding, "nr.bundle.index": float64(bundle)}
	for i, c := range chunks {
		r["blob(nr.blob.chunk."+string(rune('1'+i))+")"] = c
	}

	return r
}

func TestDecodeBlobRows(t *testing.T) {
	t.Run("gzip single chunk", func(t *testing.T) {
		got, err := decodeBlobRows([]nrdb.NRDBResult{blobRow("b", "gzip", 1, gzipB64(t, `{"a":1}`))})
		require.NoError(t, err)
		assert.Equal(t, `{"a":1}`, string(got))
	})

	t.Run("chunks of one payload are joined before decoding", func(t *testing.T) {
		full := gzipB64(t, strings.Repeat("hello world ", 50))
		a, b, c := full[:10], full[10:25], full[25:]
		got, err := decodeBlobRows([]nrdb.NRDBResult{blobRow("b", "gzip", 1, a, b, c)})
		require.NoError(t, err)
		assert.Equal(t, strings.Repeat("hello world ", 50), string(got))
	})

	t.Run("bundles are ordered by bundle index, not row order", func(t *testing.T) {
		full := gzipB64(t, "first-then-second")
		half := len(full) / 2
		rows := []nrdb.NRDBResult{
			blobRow("b", "gzip", 2, full[half:]),
			blobRow("b", "gzip", 1, full[:half]),
		}
		got, err := decodeBlobRows(rows)
		require.NoError(t, err)
		assert.Equal(t, "first-then-second", string(got))
	})

	t.Run("identity encoding is not decompressed", func(t *testing.T) {
		got, err := decodeBlobRows([]nrdb.NRDBResult{blobRow("b", "identity", 1, base64.StdEncoding.EncodeToString([]byte("plain text")))})
		require.NoError(t, err)
		assert.Equal(t, "plain text", string(got))
	})

	t.Run("missing contentEncoding sniffs gzip", func(t *testing.T) {
		got, err := decodeBlobRows([]nrdb.NRDBResult{blobRow("b", "", 1, gzipB64(t, "sniffed"))})
		require.NoError(t, err)
		assert.Equal(t, "sniffed", string(got))
	})

	t.Run("plain column name without blob() is accepted", func(t *testing.T) {
		got, err := decodeBlobRows([]nrdb.NRDBResult{{"contentEncoding": "gzip", "nr.blob.chunk.1": gzipB64(t, "x")}})
		require.NoError(t, err)
		assert.Equal(t, "x", string(got))
	})

	t.Run("unpadded base64 is accepted", func(t *testing.T) {
		got, err := decodeBlobRows([]nrdb.NRDBResult{blobRow("b", "identity", 1, strings.TrimRight(base64.StdEncoding.EncodeToString([]byte("ab")), "="))})
		require.NoError(t, err)
		assert.Equal(t, "ab", string(got))
	})

	t.Run("errors", func(t *testing.T) {
		_, err := decodeBlobRows([]nrdb.NRDBResult{{"blob.id": "b"}})
		assert.Error(t, err, "no chunks")
		_, err = decodeBlobRows([]nrdb.NRDBResult{blobRow("b", "gzip", 1, "!!!not base64!!!")})
		assert.Error(t, err)
		_, err = decodeBlobRows([]nrdb.NRDBResult{blobRow("b", "gzip", 1, base64.StdEncoding.EncodeToString([]byte("not gzip")))})
		assert.Error(t, err)
	})
}

func TestDecodeOverflowBlobs(t *testing.T) {
	rows := []nrdb.NRDBResult{
		blobRow("b1", "gzip", 1, gzipB64(t, "rest one")),
		blobRow("b2", "gzip", 1, gzipB64(t, "rest two")),
		blobRow("bad", "gzip", 1, "%%%"),
		{"contentEncoding": "gzip"}, // no blob.id: ignored
	}
	got := decodeOverflowBlobs(rows)
	assert.Equal(t, map[string]string{"b1": "rest one", "b2": "rest two"}, got)
}

func TestValidatePlaygroundRunID(t *testing.T) {
	assert.NoError(t, validatePlaygroundRunID("1ddb46c2-aa1a-4de1-904a-78fb1111987e"))
	for _, bad := range []string{"", "x' OR 1=1 --", "a b", "run;drop", "a'b", strings.Repeat("a", 129)} {
		assert.Error(t, validatePlaygroundRunID(bad), bad)
	}
}

func TestParsePlaygroundTimeout(t *testing.T) {
	d, err := parsePlaygroundTimeout("")
	require.NoError(t, err)
	assert.Equal(t, 3*time.Minute, d)

	d, err = parsePlaygroundTimeout("90s")
	require.NoError(t, err)
	assert.Equal(t, 90*time.Second, d)

	for _, bad := range []string{"abc", "0s", "-1m", "90"} {
		_, err = parsePlaygroundTimeout(bad)
		assert.Error(t, err, bad)
	}
}

func TestPlaygroundBackoff(t *testing.T) {
	want := []time.Duration{2 * time.Second, 3 * time.Second, 4500 * time.Millisecond, 6750 * time.Millisecond, 10 * time.Second, 10 * time.Second, 10 * time.Second}
	for i, w := range want {
		assert.Equal(t, w, playgroundDelay(i), "attempt %d", i)
	}
}

func TestPlaygroundExitCode(t *testing.T) {
	assert.Equal(t, 0, playgroundExitCode(playgroundStateComplete))
	assert.Equal(t, 0, playgroundExitCode(playgroundStateRunning))
	assert.Equal(t, 1, playgroundExitCode(playgroundStateFailed))
	assert.Equal(t, 2, playgroundExitCode(playgroundStateTimedOut))
}

func TestPlaygroundQueries(t *testing.T) {
	id := "abc-123"
	assert.Contains(t, playgroundConfigQuery(id), "FROM PlaygroundRunHistory WHERE run_id = 'abc-123' AND status = 'PENDING'")
	assert.Contains(t, playgroundConfigQuery(id), "blob(nr.blob.chunk.8)")
	assert.NotContains(t, playgroundConfigQuery(id), "chunk.9")
	assert.Contains(t, playgroundStatusQuery(id), "latest(status)")
	assert.Contains(t, playgroundCompletionsQuery(id), "FROM PlaygroundRunCompletionHistory WHERE run_id = 'abc-123'")
	assert.Contains(t, playgroundEvaluationsQuery(id), "FROM PlaygroundCompletionEvaluation WHERE run_id = 'abc-123'")
	q := playgroundOverflowQuery(id, []string{"b1", "b2"})
	assert.Contains(t, q, "blob.id IN ('b1', 'b2')")
	assert.Contains(t, q, "LIMIT 20")
	assert.NotContains(t, q, "LIMIT MAX")
}

// ---------------------------------------------------------------------------
// assess
// ---------------------------------------------------------------------------

func twoVariantMeta() playgroundRunMeta {
	return playgroundRunMeta{
		runID:      "run1",
		variants:   []playgroundVariantMeta{{id: "v1", label: "A", model: "gpt-4o"}, {id: "v2", label: "B", model: "claude"}},
		inputIDs:   []string{"i1", "i2"},
		evaluators: []string{"TOXICITY", "Y3VzdG9tR3VpZA"},
	}
}

func okComp(v, in string) nrdb.NRDBResult {
	return nrdb.NRDBResult{"variation_id": v, "input_id": in, "status": "success", "response": "hi " + v + in,
		"latency_ms": float64(1200), "prompt_tokens": float64(10), "completion_tokens": float64(20)}
}

func okEval(v, in, name, guid string, score float64, passed bool) nrdb.NRDBResult {
	r := nrdb.NRDBResult{"variation_id": v, "input_id": in, "metric_name": name, "status": "success", "score": score, "passed": passed, "threshold": float64(0.5)}
	if guid != "" {
		r["metric_guid"] = guid
	}

	return r
}

func fullSnapshot() playgroundSnapshot {
	snap := playgroundSnapshot{runStatus: "SUCCESS"}
	for _, v := range []string{"v1", "v2"} {
		for _, in := range []string{"i1", "i2"} {
			snap.completions = append(snap.completions, okComp(v, in))
			snap.evaluations = append(snap.evaluations,
				okEval(v, in, "TOXICITY", "", 0.1, true),
				okEval(v, in, "MY CUSTOM", "Y3VzdG9tR3VpZA", 0.9, true))
		}
	}

	return snap
}

func TestAssessComplete(t *testing.T) {
	res := assessPlaygroundRun(twoVariantMeta(), fullSnapshot(), false)

	assert.Equal(t, playgroundStateComplete, res.State)
	require.Len(t, res.Results, 4, "2 variants x 2 inputs, one entry per completion")

	first := res.Results[0]
	assert.Equal(t, "v1", first.VariationID)
	assert.Equal(t, "A", first.Label)
	assert.Equal(t, "i1", first.InputID)
	assert.Equal(t, "hi v1i1", *first.Response)
	assert.Equal(t, 1200.0, *first.LatencyMs)
	assert.Equal(t, 10.0, *first.PromptTokens)
	assert.Equal(t, 20.0, *first.CompletionTokens)
	require.Len(t, first.Evaluations, 2)

	managed, custom := first.Evaluations[0], first.Evaluations[1]
	assert.Equal(t, "TOXICITY", managed.Evaluator)
	assert.Equal(t, 0.1, *managed.Score)
	assert.True(t, *managed.Passed)
	assert.Equal(t, 0.5, *managed.Threshold)
	assert.Equal(t, "MY CUSTOM", custom.Evaluator, "custom evaluator is shown by name, found via its guid")
	assert.Equal(t, "Y3VzdG9tR3VpZA", custom.ID)
}

func TestAssessRunStatusAloneIsNotDone(t *testing.T) {
	// SUCCESS only means queued: no completions yet -> still running
	res := assessPlaygroundRun(twoVariantMeta(), playgroundSnapshot{runStatus: "SUCCESS"}, false)
	assert.Equal(t, playgroundStateRunning, res.State)
	for _, r := range res.Results {
		assert.Equal(t, playgroundStatusPending, r.Status)
	}
}

func TestAssessStatusMustBeTerminal(t *testing.T) {
	snap := fullSnapshot()
	snap.runStatus = "PENDING"
	assert.Equal(t, playgroundStateRunning, assessPlaygroundRun(twoVariantMeta(), snap, false).State)

	snap.runStatus = ""
	res := assessPlaygroundRun(twoVariantMeta(), snap, false)
	assert.Equal(t, playgroundStateRunning, res.State)
	assert.Equal(t, "PENDING", res.RunStatus, "unknown status is shown as PENDING")
}

func TestAssessWaitsForEveryEvaluator(t *testing.T) {
	snap := fullSnapshot()
	snap.evaluations = snap.evaluations[:len(snap.evaluations)-1] // last custom evaluation missing

	res := assessPlaygroundRun(twoVariantMeta(), snap, false)
	assert.Equal(t, playgroundStateRunning, res.State)
	assert.Equal(t, playgroundStatusPending, res.Results[3].Evaluations[1].Status)

	res = assessPlaygroundRun(twoVariantMeta(), snap, true)
	assert.Equal(t, playgroundStateTimedOut, res.State)
	assert.Equal(t, playgroundStatusMissing, res.Results[3].Evaluations[1].Status)
	assert.Equal(t, playgroundStatusSuccess, res.Results[0].Evaluations[0].Status, "finished parts are kept")
}

func TestAssessMissingCompletionOnTimeout(t *testing.T) {
	snap := fullSnapshot()
	snap.completions = snap.completions[:3]

	res := assessPlaygroundRun(twoVariantMeta(), snap, true)
	assert.Equal(t, playgroundStateTimedOut, res.State)
	assert.Equal(t, playgroundStatusMissing, res.Results[3].Status)
	assert.Nil(t, res.Results[3].Response)
}

func TestAssessFailedCompletionNeedsNoEvaluation(t *testing.T) {
	snap := fullSnapshot()
	snap.completions[0] = nrdb.NRDBResult{"variation_id": "v1", "input_id": "i1", "status": "failed", "error": "rate limited"}
	snap.evaluations = snap.evaluations[2:] // v1/i1 has no evaluations, as it never produced a response

	res := assessPlaygroundRun(twoVariantMeta(), snap, false)
	assert.Equal(t, playgroundStateComplete, res.State)
	assert.Equal(t, playgroundStatusFailed, res.Results[0].Status)
	assert.Equal(t, "rate limited", res.Results[0].Error)
	assert.Empty(t, res.Results[0].Evaluations)
	assert.Nil(t, res.Results[0].Response)
}

func TestAssessDroppedVariation(t *testing.T) {
	snap := fullSnapshot()
	// v2 was dropped before running: one failed completion with no input id
	var comps []nrdb.NRDBResult
	for _, c := range snap.completions {
		if rowString(c, "variation_id") == "v1" {
			comps = append(comps, c)
		}
	}
	comps = append(comps, nrdb.NRDBResult{"variation_id": "v2", "status": "failed", "error": "model not available"})
	snap.completions = comps

	res := assessPlaygroundRun(twoVariantMeta(), snap, false)
	assert.Equal(t, playgroundStateComplete, res.State)
	require.Len(t, res.Results, 4)
	for _, r := range res.Results[2:] {
		assert.Equal(t, "v2", r.VariationID)
		assert.Equal(t, playgroundStatusFailed, r.Status)
		assert.Equal(t, "model not available", r.Error)
	}
}

func TestAssessFailedEvaluation(t *testing.T) {
	snap := fullSnapshot()
	snap.evaluations[1] = nrdb.NRDBResult{"variation_id": "v1", "input_id": "i1", "metric_name": "MY CUSTOM", "metric_guid": "Y3VzdG9tR3VpZA", "status": "failed", "error": "judge timed out"}

	res := assessPlaygroundRun(twoVariantMeta(), snap, false)
	assert.Equal(t, playgroundStateComplete, res.State, "a failed evaluation is still a finished evaluation")
	ev := res.Results[0].Evaluations[1]
	assert.Equal(t, playgroundStatusFailed, ev.Status)
	assert.Equal(t, "judge timed out", ev.Error)
	assert.Nil(t, ev.Score)
}

func TestAssessFailedEvaluationWithoutNameCountsForAllEvaluators(t *testing.T) {
	snap := fullSnapshot()
	snap.evaluations = []nrdb.NRDBResult{}
	for _, v := range []string{"v1", "v2"} {
		for _, in := range []string{"i1", "i2"} {
			snap.evaluations = append(snap.evaluations, nrdb.NRDBResult{"variation_id": v, "input_id": in, "status": "failed", "error": "evaluator service down"})
		}
	}
	res := assessPlaygroundRun(twoVariantMeta(), snap, false)
	assert.Equal(t, playgroundStateComplete, res.State)
	for _, r := range res.Results {
		require.Len(t, r.Evaluations, 2)
		for _, ev := range r.Evaluations {
			assert.Equal(t, playgroundStatusFailed, ev.Status)
		}
	}
}

func TestAssessRunFailed(t *testing.T) {
	res := assessPlaygroundRun(twoVariantMeta(), playgroundSnapshot{runStatus: "FAILED"}, false)
	assert.Equal(t, playgroundStateFailed, res.State)
	assert.Equal(t, "FAILED", res.RunStatus)
}

func TestAssessNoInputs(t *testing.T) {
	meta := playgroundRunMeta{runID: "r", variants: []playgroundVariantMeta{{id: "v1"}}}
	snap := playgroundSnapshot{runStatus: "SUCCESS", completions: []nrdb.NRDBResult{{"variation_id": "v1", "status": "success", "response": "x"}}}
	res := assessPlaygroundRun(meta, snap, false)
	assert.Equal(t, playgroundStateComplete, res.State)
	require.Len(t, res.Results, 1)
	assert.Empty(t, res.Results[0].InputID)
}

func TestAssessDatasetRun(t *testing.T) {
	// Dataset runs store no inputs; the 3 dataset rows are the expected inputs.
	meta := playgroundRunMeta{runID: "r", variants: []playgroundVariantMeta{{id: "v1"}}, expectedInputCount: 3}
	snap := playgroundSnapshot{runStatus: "SUCCESS", completions: []nrdb.NRDBResult{
		{"variation_id": "v1", "input_id": "r1", "status": "success", "response": "x"},
		{"variation_id": "v1", "input_id": "r2", "status": "success", "response": "y"},
	}}

	res := assessPlaygroundRun(meta, snap, false)
	assert.Equal(t, playgroundStateRunning, res.State, "third dataset row has no completion yet")
	require.Len(t, res.Results, 3)
	assert.Equal(t, playgroundStatusPending, res.Results[2].Status)
	assert.Empty(t, res.Results[2].InputID)

	snap.completions = append(snap.completions, nrdb.NRDBResult{"variation_id": "v1", "input_id": "r3", "status": "success", "response": "z"})
	res = assessPlaygroundRun(meta, snap, false)
	assert.Equal(t, playgroundStateComplete, res.State)
	assert.Equal(t, "r3", res.Results[2].InputID)
}

func TestAssessResponseOverflow(t *testing.T) {
	long := strings.Repeat("a", playgroundResponseInlineMax)
	meta := playgroundRunMeta{runID: "r", variants: []playgroundVariantMeta{{id: "v1"}}}
	comp := nrdb.NRDBResult{"variation_id": "v1", "status": "success", "response": long, "blob.id": "blob-1"}

	t.Run("overflow is appended", func(t *testing.T) {
		snap := playgroundSnapshot{runStatus: "SUCCESS", completions: []nrdb.NRDBResult{comp}, overflow: map[string]string{"blob-1": "TAIL"}}
		res := assessPlaygroundRun(meta, snap, false)
		assert.Equal(t, long+"TAIL", *res.Results[0].Response)
		assert.False(t, res.Results[0].ResponseTruncated)
	})

	t.Run("unreadable blob keeps the inline text and says truncated", func(t *testing.T) {
		snap := playgroundSnapshot{runStatus: "SUCCESS", completions: []nrdb.NRDBResult{comp}, overflow: map[string]string{}}
		res := assessPlaygroundRun(meta, snap, false)
		assert.Equal(t, long, *res.Results[0].Response)
		assert.True(t, res.Results[0].ResponseTruncated)
	})

	t.Run("exactly 4096 characters without a blob is complete: only a longer value goes to a blob", func(t *testing.T) {
		c := nrdb.NRDBResult{"variation_id": "v1", "status": "success", "response": long}
		res := assessPlaygroundRun(meta, playgroundSnapshot{runStatus: "SUCCESS", completions: []nrdb.NRDBResult{c}}, false)
		assert.False(t, res.Results[0].ResponseTruncated)
	})

	t.Run("a text longer than 4096 UTF-16 units without a blob cannot be complete", func(t *testing.T) {
		emoji := strings.Repeat("😀", playgroundResponseInlineMax/2+1) // 2049 emoji = 4098 units, 2049 characters
		c := nrdb.NRDBResult{"variation_id": "v1", "status": "success", "response": emoji}
		res := assessPlaygroundRun(meta, playgroundSnapshot{runStatus: "SUCCESS", completions: []nrdb.NRDBResult{c}}, false)
		assert.True(t, res.Results[0].ResponseTruncated)
	})

	t.Run("short response is not flagged", func(t *testing.T) {
		c := nrdb.NRDBResult{"variation_id": "v1", "status": "success", "response": "short"}
		res := assessPlaygroundRun(meta, playgroundSnapshot{runStatus: "SUCCESS", completions: []nrdb.NRDBResult{c}}, false)
		assert.False(t, res.Results[0].ResponseTruncated)
	})
}

func TestAssessStartedAt(t *testing.T) {
	ms := float64(1796028278871)
	res := assessPlaygroundRun(twoVariantMeta(), playgroundSnapshot{runStatus: "PENDING", startedAt: &ms}, false)
	assert.Equal(t, "2026-11-30T08:44:38Z", res.StartedAt)
}

// ---------------------------------------------------------------------------
// config + polling, with a fake NRQL and a fake clock
// ---------------------------------------------------------------------------

type fakeNRQL struct {
	t       *testing.T
	calls   map[string]int
	queries []string
	config  []nrdb.NRDBResult
	status  func(call int) []nrdb.NRDBResult
	comps   func(call int) []nrdb.NRDBResult
	evals   func(call int) []nrdb.NRDBResult
	overlow []nrdb.NRDBResult
	failOn  func(kind string, call int) error
}

func (f *fakeNRQL) run(_ context.Context, q string) ([]nrdb.NRDBResult, error) {
	kind := ""
	switch {
	case strings.Contains(q, "AND status = 'PENDING'"):
		kind = "config"
	case strings.Contains(q, "latest(status)"):
		kind = "status"
	case strings.Contains(q, "blob.id IN ("):
		kind = "overflow"
	case strings.Contains(q, "FROM PlaygroundRunCompletionHistory"):
		kind = "comps"
	case strings.Contains(q, "FROM PlaygroundCompletionEvaluation"):
		kind = "evals"
	default:
		f.t.Fatalf("unexpected query: %s", q)
	}
	// NRQL rejects blob() queries that can return more than 20 rows.
	if strings.Contains(q, "blob(nr.blob.chunk") && !strings.Contains(q, "LIMIT 20") && !strings.Contains(q, "LIMIT 10") {
		return nil, errors.New("Max value for OFFSET+LIMIT is 20")
	}
	if f.calls == nil {
		f.calls = map[string]int{}
	}
	f.queries = append(f.queries, q)
	f.calls[kind]++
	n := f.calls[kind]

	if f.failOn != nil {
		if err := f.failOn(kind, n); err != nil {
			return nil, err
		}
	}

	switch kind {
	case "config":
		return f.config, nil
	case "status":
		return f.status(n), nil
	case "comps":
		return f.comps(n), nil
	case "evals":
		return f.evals(n), nil
	default:
		return f.overlow, nil
	}
}

type fakeClock struct {
	now    time.Time
	sleeps []time.Duration
}

func (c *fakeClock) Now() time.Time { return c.now }
func (c *fakeClock) Sleep(_ context.Context, d time.Duration) error {
	c.sleeps = append(c.sleeps, d)
	c.now = c.now.Add(d)

	return nil
}

func (c *fakeClock) opts(wait bool, timeout time.Duration) (playgroundPollOptions, *bytes.Buffer) {
	var buf bytes.Buffer

	return playgroundPollOptions{wait: wait, timeout: timeout, sleep: c.Sleep, now: c.Now, progress: &buf}, &buf
}

func newClock() *fakeClock { return &fakeClock{now: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)} }

func status(s string) []nrdb.NRDBResult {
	return []nrdb.NRDBResult{{"status": s, "startedAt": float64(1796028278871)}}
}

func TestLoadPlaygroundRunMeta(t *testing.T) {
	cfg := `{"variations":[{"variationId":"v1","labelName":"A","modelId":"gpt-4o"},{"variationId":"v2","labelName":"B","modelId":"claude"}],
	"inputs":[{"inputId":"i1"},{"inputId":"i2"}],"evaluators":["TOXICITY","guid1"]}`

	f := &fakeNRQL{t: t, config: []nrdb.NRDBResult{blobRow("cfg", "gzip", 1, gzipB64(t, cfg))}}
	meta, err := loadPlaygroundRunMeta(context.Background(), f.run, "run1")
	require.NoError(t, err)
	assert.Equal(t, []playgroundVariantMeta{{"v1", "A", "gpt-4o"}, {"v2", "B", "claude"}}, meta.variants)
	assert.Equal(t, []string{"i1", "i2"}, meta.inputIDs)
	assert.Equal(t, []string{"TOXICITY", "guid1"}, meta.evaluators)

	t.Run("dataset run", func(t *testing.T) {
		ds := `{"variations":[{"variationId":"v1"}],"inputs":[],"dataset":{"rows":["1","2","3"]}}`
		f := &fakeNRQL{t: t, config: []nrdb.NRDBResult{blobRow("cfg", "gzip", 1, gzipB64(t, ds))}}
		meta, err := loadPlaygroundRunMeta(context.Background(), f.run, "run1")
		require.NoError(t, err)
		assert.Equal(t, 3, meta.expectedInputCount)
		assert.Empty(t, meta.inputIDs)
	})

	t.Run("unknown run", func(t *testing.T) {
		f := &fakeNRQL{t: t}
		_, err := loadPlaygroundRunMeta(context.Background(), f.run, "nope")
		assert.ErrorIs(t, err, errPlaygroundRunNotFound)
	})

	t.Run("garbage config", func(t *testing.T) {
		f := &fakeNRQL{t: t, config: []nrdb.NRDBResult{blobRow("cfg", "gzip", 1, gzipB64(t, "not json"))}}
		_, err := loadPlaygroundRunMeta(context.Background(), f.run, "run1")
		assert.Error(t, err)
	})

	t.Run("query error", func(t *testing.T) {
		f := &fakeNRQL{t: t, failOn: func(string, int) error { return errors.New("boom") }}
		_, err := loadPlaygroundRunMeta(context.Background(), f.run, "run1")
		assert.ErrorContains(t, err, "boom")
	})
}

func TestGetResultsSingleReadDoesNotPoll(t *testing.T) {
	clock := newClock()
	f := &fakeNRQL{t: t,
		status: func(int) []nrdb.NRDBResult { return status("PENDING") },
		comps:  func(int) []nrdb.NRDBResult { return nil },
		evals:  func(int) []nrdb.NRDBResult { return nil },
	}
	opts, progress := clock.opts(false, time.Minute)

	res, err := getPlaygroundResults(context.Background(), f.run, twoVariantMeta(), opts)
	require.NoError(t, err)
	assert.Equal(t, playgroundStateRunning, res.State)
	assert.Equal(t, 1, f.calls["status"])
	assert.Empty(t, clock.sleeps)
	assert.Empty(t, progress.String())
	assert.Equal(t, 0, playgroundExitCode(res.State))
}

func TestGetResultsPollsUntilComplete(t *testing.T) {
	clock := newClock()
	full := fullSnapshot()
	f := &fakeNRQL{t: t,
		// status turns SUCCESS on the 4th check; rows are only read from then on
		status: func(n int) []nrdb.NRDBResult {
			if n < 4 {
				return status("PENDING")
			}

			return status("SUCCESS")
		},
		comps: func(n int) []nrdb.NRDBResult {
			if n < 3 {
				return full.completions[:n]
			}

			return full.completions
		},
		evals: func(n int) []nrdb.NRDBResult {
			if n < 3 {
				return nil
			}

			return full.evaluations
		},
	}
	opts, progress := clock.opts(true, 3*time.Minute)

	res, err := getPlaygroundResults(context.Background(), f.run, twoVariantMeta(), opts)
	require.NoError(t, err)

	assert.Equal(t, playgroundStateComplete, res.State)
	assert.Equal(t, 0, playgroundExitCode(res.State))
	assert.Equal(t, 6, f.calls["status"])
	assert.Equal(t, 3, f.calls["comps"])
	assert.Equal(t, []time.Duration{2 * time.Second, 3 * time.Second, 4500 * time.Millisecond, 6750 * time.Millisecond, 10 * time.Second}, clock.sleeps,
		"backs off 2s, 3s, 4.5s, 6.75s, 10s")
	assert.Equal(t, 0, f.calls["overflow"], "no blob fetch when no response has a blob")
	assert.Equal(t, 5, strings.Count(progress.String(), "next check in"))
	assert.Contains(t, progress.String(), "completions 1/4")
	assert.Contains(t, progress.String(), "status PENDING")
}

func TestGetResultsTimeoutKeepsPartialResults(t *testing.T) {
	clock := newClock()
	full := fullSnapshot()
	f := &fakeNRQL{t: t,
		status: func(int) []nrdb.NRDBResult { return status("SUCCESS") },
		comps:  func(int) []nrdb.NRDBResult { return full.completions[:2] }, // never finishes
		evals:  func(int) []nrdb.NRDBResult { return full.evaluations[:2] },
	}
	opts, _ := clock.opts(true, 20*time.Second)

	res, err := getPlaygroundResults(context.Background(), f.run, twoVariantMeta(), opts)
	require.NoError(t, err)

	assert.Equal(t, playgroundStateTimedOut, res.State)
	assert.Equal(t, 2, playgroundExitCode(res.State))
	require.Len(t, res.Results, 4)
	assert.Equal(t, playgroundStatusSuccess, res.Results[0].Status, "partial results are kept")
	assert.Equal(t, playgroundStatusMissing, res.Results[3].Status)

	var total time.Duration
	for _, s := range clock.sleeps {
		total += s
	}
	assert.Equal(t, 20*time.Second, total, "the last sleep is cut short so the timeout is honoured")
	assert.LessOrEqual(t, clock.sleeps[len(clock.sleeps)-1], 10*time.Second)
}

func TestGetResultsRunFailedStopsPolling(t *testing.T) {
	clock := newClock()
	f := &fakeNRQL{t: t,
		status: func(int) []nrdb.NRDBResult { return status("FAILED") },
		comps:  func(int) []nrdb.NRDBResult { return nil },
		evals:  func(int) []nrdb.NRDBResult { return nil },
	}
	opts, _ := clock.opts(true, time.Minute)

	res, err := getPlaygroundResults(context.Background(), f.run, twoVariantMeta(), opts)
	require.NoError(t, err)
	assert.Equal(t, playgroundStateFailed, res.State)
	assert.Equal(t, 1, playgroundExitCode(res.State))
	assert.Empty(t, clock.sleeps)
}

func TestGetResultsReadsOverflowOnlyOnceAtTheEnd(t *testing.T) {
	clock := newClock()
	long := strings.Repeat("z", playgroundResponseInlineMax)
	meta := playgroundRunMeta{runID: "run1", variants: []playgroundVariantMeta{{id: "v1"}}}
	comp := nrdb.NRDBResult{"variation_id": "v1", "status": "success", "response": long, "blob.id": "b1"}

	f := &fakeNRQL{t: t,
		status: func(n int) []nrdb.NRDBResult {
			if n < 3 {
				return status("PENDING")
			}

			return status("SUCCESS")
		},
		comps: func(n int) []nrdb.NRDBResult {
			if n < 2 {
				return nil
			}

			return []nrdb.NRDBResult{comp}
		},
		evals:   func(int) []nrdb.NRDBResult { return nil },
		overlow: []nrdb.NRDBResult{blobRow("b1", "gzip", 1, gzipB64(t, "-the-tail"))},
	}
	opts, _ := clock.opts(true, time.Minute)

	res, err := getPlaygroundResults(context.Background(), f.run, meta, opts)
	require.NoError(t, err)
	assert.Equal(t, playgroundStateComplete, res.State)
	assert.Equal(t, long+"-the-tail", *res.Results[0].Response)
	assert.False(t, res.Results[0].ResponseTruncated)
	assert.Equal(t, 1, f.calls["overflow"])
}

func TestGetResultsOverflowFailureKeepsResults(t *testing.T) {
	clock := newClock()
	long := strings.Repeat("z", playgroundResponseInlineMax)
	meta := playgroundRunMeta{runID: "run1", variants: []playgroundVariantMeta{{id: "v1"}}}
	f := &fakeNRQL{t: t,
		status: func(int) []nrdb.NRDBResult { return status("SUCCESS") },
		comps: func(int) []nrdb.NRDBResult {
			return []nrdb.NRDBResult{{"variation_id": "v1", "status": "success", "response": long, "blob.id": "b1"}}
		},
		evals: func(int) []nrdb.NRDBResult { return nil },
		failOn: func(kind string, _ int) error {
			if kind == "overflow" {
				return errors.New("nrql down")
			}

			return nil
		},
	}
	opts, progress := clock.opts(false, time.Minute)

	res, err := getPlaygroundResults(context.Background(), f.run, meta, opts)
	require.NoError(t, err)
	assert.Equal(t, playgroundStateComplete, res.State)
	assert.True(t, res.Results[0].ResponseTruncated)
	assert.Equal(t, long, *res.Results[0].Response)
	assert.Contains(t, progress.String(), "could not read long responses")
}

func TestGetResultsTransientErrorsWhileWaiting(t *testing.T) {
	clock := newClock()
	full := fullSnapshot()
	f := &fakeNRQL{t: t,
		status: func(int) []nrdb.NRDBResult { return status("SUCCESS") },
		comps:  func(int) []nrdb.NRDBResult { return full.completions },
		evals:  func(int) []nrdb.NRDBResult { return full.evaluations },
		failOn: func(kind string, n int) error {
			if kind == "status" && n <= 2 {
				return errors.New("503")
			}

			return nil
		},
	}
	opts, progress := clock.opts(true, time.Minute)

	res, err := getPlaygroundResults(context.Background(), f.run, twoVariantMeta(), opts)
	require.NoError(t, err)
	assert.Equal(t, playgroundStateComplete, res.State)
	assert.Equal(t, 2, strings.Count(progress.String(), "warning"))
}

func TestGetResultsGivesUpAfterRepeatedErrors(t *testing.T) {
	clock := newClock()
	f := &fakeNRQL{t: t, failOn: func(string, int) error { return errors.New("503") }}
	opts, _ := clock.opts(true, time.Hour)

	_, err := getPlaygroundResults(context.Background(), f.run, twoVariantMeta(), opts)
	assert.ErrorContains(t, err, "503")
	assert.Equal(t, playgroundMaxPollErrors, f.calls["status"])
}

func TestGetResultsSingleReadErrorIsNotRetried(t *testing.T) {
	clock := newClock()
	f := &fakeNRQL{t: t, failOn: func(string, int) error { return errors.New("401") }}
	opts, _ := clock.opts(false, time.Minute)

	_, err := getPlaygroundResults(context.Background(), f.run, twoVariantMeta(), opts)
	assert.ErrorContains(t, err, "401")
	assert.Equal(t, 1, f.calls["status"])
}

func TestGetResultsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &fakeNRQL{t: t,
		status: func(int) []nrdb.NRDBResult { return status("PENDING") },
		comps:  func(int) []nrdb.NRDBResult { return nil },
		evals:  func(int) []nrdb.NRDBResult { return nil },
	}
	opts := playgroundPollOptions{wait: true, timeout: time.Hour, now: time.Now,
		sleep: func(context.Context, time.Duration) error { cancel(); return context.Canceled }}

	_, err := getPlaygroundResults(ctx, f.run, twoVariantMeta(), opts)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestAIMonitoringPlaygroundResultsCommand(t *testing.T) {
	assert.Equal(t, "playground", cmdPlayground.Name())
	assert.Equal(t, "results", cmdPlaygroundResults.Name())
	assert.Equal(t, cmdPlayground, cmdPlaygroundResults.Parent())
	assert.Equal(t, Command, cmdPlayground.Parent())

	testcobra.CheckCobraMetadata(t, cmdPlayground)
	testcobra.CheckCobraMetadata(t, cmdPlaygroundResults)
	testcobra.CheckCobraRequiredFlags(t, cmdPlaygroundResults, []string{"run-id"})

	assert.NotNil(t, cmdPlaygroundResults.Flag("wait"))
	assert.Equal(t, "3m0s", cmdPlaygroundResults.Flag("timeout").DefValue)
}

func TestRunPlaygroundResultsRejectsBadInputBeforeAnyRequest(t *testing.T) {
	_, err := runPlaygroundResults(context.Background(), "x' OR 1=1", false, "")
	assert.ErrorContains(t, err, "invalid --run-id")

	_, err = runPlaygroundResults(context.Background(), "abc", true, "nonsense")
	assert.ErrorContains(t, err, "invalid --timeout")
}

func TestGetResultsReadsOverflowInBatches(t *testing.T) {
	clock := newClock()
	long := strings.Repeat("z", playgroundResponseInlineMax)
	meta := playgroundRunMeta{runID: "run1", variants: []playgroundVariantMeta{{id: "v1"}}}

	var comps []nrdb.NRDBResult
	for i := 0; i < 25; i++ {
		in := string(rune('a' + i))
		meta.inputIDs = append(meta.inputIDs, in)
		comps = append(comps, nrdb.NRDBResult{"variation_id": "v1", "input_id": in, "status": "success", "response": long, "blob.id": "blob" + in})
	}
	// one unsafe id must never be put into a query
	comps[0]["blob.id"] = "x') OR 1=1 --"

	f := &fakeNRQL{t: t,
		status: func(int) []nrdb.NRDBResult { return status("SUCCESS") },
		comps:  func(int) []nrdb.NRDBResult { return comps },
		evals:  func(int) []nrdb.NRDBResult { return nil },
	}
	opts, _ := clock.opts(false, time.Minute)

	res, err := getPlaygroundResults(context.Background(), f.run, meta, opts)
	require.NoError(t, err)
	assert.Equal(t, playgroundStateComplete, res.State)

	assert.Equal(t, 3, f.calls["overflow"], "24 safe ids in batches of 10")
	for _, q := range f.queries {
		if strings.Contains(q, "blob.id IN") {
			assert.LessOrEqual(t, strings.Count(q, "'blob"), playgroundBlobBatchSize)
			assert.NotContains(t, q, "OR 1=1")
		}
	}
	assert.True(t, res.Results[0].ResponseTruncated, "unsafe blob id is skipped and reported as truncated")
}

func TestGetResultsReadsCompletionsOnlyAfterRunStatusIsFinal(t *testing.T) {
	clock := newClock()
	full := fullSnapshot()
	f := &fakeNRQL{t: t,
		status: func(n int) []nrdb.NRDBResult {
			if n < 3 {
				return status("PENDING")
			}

			return status("SUCCESS")
		},
		comps: func(int) []nrdb.NRDBResult { return full.completions },
		evals: func(int) []nrdb.NRDBResult { return full.evaluations },
	}
	opts, _ := clock.opts(true, time.Minute)

	res, err := getPlaygroundResults(context.Background(), f.run, twoVariantMeta(), opts)
	require.NoError(t, err)
	assert.Equal(t, playgroundStateComplete, res.State)
	assert.Equal(t, 3, f.calls["status"])
	assert.Equal(t, 1, f.calls["comps"], "no completion reads while the status is PENDING")
	assert.Equal(t, 1, f.calls["evals"])
}

func TestGetResultsFailedRunStillReadsPartialResults(t *testing.T) {
	clock := newClock()
	full := fullSnapshot()
	f := &fakeNRQL{t: t,
		status: func(int) []nrdb.NRDBResult { return status("FAILED") },
		comps:  func(int) []nrdb.NRDBResult { return full.completions[:1] },
		evals:  func(int) []nrdb.NRDBResult { return nil },
	}
	opts, _ := clock.opts(true, time.Minute)

	res, err := getPlaygroundResults(context.Background(), f.run, twoVariantMeta(), opts)
	require.NoError(t, err)
	assert.Equal(t, playgroundStateFailed, res.State)
	assert.Equal(t, playgroundStatusSuccess, res.Results[0].Status, "partial results are printed")
}

func TestGetResultsReturnsWhatWasReadWhenPollingFails(t *testing.T) {
	clock := newClock()
	f := &fakeNRQL{t: t,
		status: func(int) []nrdb.NRDBResult { return status("PENDING") },
		comps:  func(int) []nrdb.NRDBResult { return nil },
		evals:  func(int) []nrdb.NRDBResult { return nil },
		failOn: func(kind string, call int) error {
			if kind == "status" && call >= 2 {
				return errors.New("503")
			}

			return nil
		},
	}
	opts, _ := clock.opts(true, time.Hour)

	res, err := getPlaygroundResults(context.Background(), f.run, twoVariantMeta(), opts)
	assert.ErrorContains(t, err, "503")
	assert.True(t, hasPlaygroundResults(res), "the first read is returned with the error")
	assert.Equal(t, "run1", res.RunID)
}

func TestHasPlaygroundResults(t *testing.T) {
	assert.False(t, hasPlaygroundResults(playgroundResults{}))
	assert.False(t, hasPlaygroundResults(playgroundResults{RunID: "r"}))
	assert.False(t, hasPlaygroundResults(playgroundResults{Results: []playgroundResult{{}}}))
	assert.True(t, hasPlaygroundResults(playgroundResults{RunID: "r", Results: []playgroundResult{{}}}))
}
