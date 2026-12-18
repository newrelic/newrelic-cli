//go:build unit

package aimonitoring

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
)

// ---------------------------------------------------------------------------
// flag parsing
// ---------------------------------------------------------------------------

func TestParsePlaygroundSince(t *testing.T) {
	ok := map[string]string{
		"":                         "30 days ago",
		"30 days ago":              "30 days ago",
		"1 day ago":                "1 days ago",
		"7 DAYS AGO":               "7 days ago",
		"2 hours ago":              "2 hours ago",
		"90m":                      "90 minutes ago",
		"12h":                      "12 hours ago",
		"7d":                       "7 days ago",
		"2w":                       "2 weeks ago",
		" 7d ":                     "7 days ago",
		"2026-11-01":               "'2026-11-01'",
		"2026-11-01T10:00:00Z":     "'2026-11-01T10:00:00Z'",
		"2026-11-01 10:00":         "'2026-11-01 10:00'",
		"2026-11-01T10:00:00.123Z": "'2026-11-01T10:00:00.123Z'",
	}
	for in, want := range ok {
		got, err := parsePlaygroundSince(in)
		require.NoError(t, err, in)
		assert.Equal(t, want, got, in)
	}

	for _, bad := range []string{"yesterday", "0d", "0 days ago", "-1d", "7", "7x", "1 day ago; DROP", "7d' OR 1=1", "2026-13", "30 days", "now"} {
		_, err := parsePlaygroundSince(bad)
		assert.Error(t, err, bad)
	}
}

func TestParsePlaygroundHistoryLimit(t *testing.T) {
	for _, n := range []int{1, 30, 100} {
		got, err := parsePlaygroundHistoryLimit(n)
		require.NoError(t, err)
		assert.Equal(t, n, got)
	}
	for _, n := range []int{0, -1, 101, 1000} {
		_, err := parsePlaygroundHistoryLimit(n)
		assert.Error(t, err, n)
	}
}

func TestSplitFilterValues(t *testing.T) {
	assert.Equal(t, []string{"a", "b", "c"}, splitFilterValues([]string{"a,b", " c "}))
	assert.Equal(t, []string{"gpt-4o"}, splitFilterValues([]string{"gpt-4o,", ",", ""}))
	assert.Empty(t, splitFilterValues(nil))
}

func TestPlaygroundEvaluatorLabel(t *testing.T) {
	cases := map[string]string{
		"ANSWER_RELEVANCY":            "Answer relevancy",
		"TOXICITY":                    "Toxicity",
		"JAILBREAK":                   "Jailbreak",
		"PII_LEAKAGE":                 "PII leakage",
		"PROMPT_INJECTION":            "Prompt injection",
		"BIAS":                        "Bias",
		"MICROSOFT FOUNDRY EVALUATOR": "MICROSOFT FOUNDRY EVALUATOR", // has spaces: a custom name
		"BEDROCK MANTLE TEST":         "BEDROCK MANTLE TEST",
		"my_custom":                   "my_custom",
		"Mixed Case":                  "Mixed Case",
		"":                            "",
	}
	for in, want := range cases {
		assert.Equal(t, want, playgroundEvaluatorLabel(in), in)
	}
}

// ---------------------------------------------------------------------------
// stored config
// ---------------------------------------------------------------------------

func parseCfg(t *testing.T, s string) playgroundHistoryConfig {
	t.Helper()
	var c playgroundHistoryConfig
	require.NoError(t, json.Unmarshal([]byte(s), &c))

	return c
}

func TestVariableNames(t *testing.T) {
	t.Run("names come from the input rows, in first-seen order, without duplicates", func(t *testing.T) {
		c := parseCfg(t, `{"variations":[{"messages":[{"content":"hello {{ignored}}"}]}],
			"inputs":[{"values":[{"name":"topic","value":"SECRET1"},{"name":"tone","value":"SECRET2"}]},
			          {"values":[{"name":"topic","value":"SECRET3"},{"name":"extra","value":"x"}]}]}`)
		assert.Equal(t, []string{"topic", "tone", "extra"}, variableNamesFromConfig(c))
	})

	t.Run("no input rows (dataset run): placeholders of the prompt messages", func(t *testing.T) {
		c := parseCfg(t, `{"variations":[{"messages":[{"content":"Answer {{input}} in {{lang}}"}]},{"messages":[{"content":"{{input}} {{ctx-1}} {{_x}}"}]}],"inputs":[]}`)
		assert.Equal(t, []string{"input", "lang", "ctx-1", "_x"}, variableNamesFromConfig(c))
	})

	t.Run("things that are not placeholders", func(t *testing.T) {
		c := parseCfg(t, `{"variations":[{"messages":[{"content":"{{ spaced }} {single} {{1bad}} {{}} text"}]}]}`)
		assert.Equal(t, []string{}, variableNamesFromConfig(c))
	})

	t.Run("older object shape of values", func(t *testing.T) {
		c := parseCfg(t, `{"inputs":[{"values":{"b":"1","a":"2"}}]}`)
		assert.Equal(t, []string{"a", "b"}, variableNamesFromConfig(c))
	})

	t.Run("values are never part of the result", func(t *testing.T) {
		c := parseCfg(t, `{"inputs":[{"values":[{"name":"card","value":"4111111111111111"}]}]}`)
		out, err := json.Marshal(variableNamesFromConfig(c))
		require.NoError(t, err)
		assert.NotContains(t, string(out), "4111")
	})

	t.Run("empty and malformed values are skipped", func(t *testing.T) {
		c := parseCfg(t, `{"inputs":[{},{"values":null},{"values":"text"},{"values":[{"name":""}]}]}`)
		assert.Equal(t, []string{}, variableNamesFromConfig(c))
	})
}

func TestVariantsFromConfig(t *testing.T) {
	c := parseCfg(t, `{"variations":[{"variationId":"v1","labelName":"A","modelId":"gpt-4o"},{"variationId":"v2","modelId":"claude"},{}]}`)
	assert.Equal(t, []playgroundHistoryVariant{{"A", "gpt-4o"}, {"v2", "claude"}, {"—", ""}}, variantsFromConfig(c))
	assert.Equal(t, []playgroundHistoryVariant{}, variantsFromConfig(playgroundHistoryConfig{}))
}

// ---------------------------------------------------------------------------
// queries
// ---------------------------------------------------------------------------

func TestPlaygroundHistoryQueries(t *testing.T) {
	q := playgroundHistoryRunsQuery(1001992199, "30 days ago", nil)
	assert.Equal(t, "SELECT run_id, started_at, timestamp FROM PlaygroundRunHistory WHERE triggered_by = 1001992199 AND status = 'PENDING' SINCE 30 days ago LIMIT 100", q)

	at := int64(1796028278971)
	q = playgroundHistoryRunsQuery(7, "'2026-11-01'", &at)
	assert.Contains(t, q, "AND started_at <= 1796028278971")
	assert.Contains(t, q, "SINCE '2026-11-01'")

	ids := []string{"a-1", "b_2"}
	assert.Equal(t, "SELECT latest(status) AS status FROM PlaygroundRunHistory WHERE run_id IN ('a-1', 'b_2') FACET run_id SINCE 100 LIMIT MAX",
		playgroundHistoryStatusQuery(ids, 100))
	assert.Equal(t, "SELECT uniques(metric_name, 100) FROM PlaygroundCompletionEvaluation WHERE run_id IN ('a-1', 'b_2') FACET run_id SINCE 100 LIMIT MAX",
		playgroundHistoryEvaluatorsQuery(ids, 100))

	cq := playgroundHistoryConfigQuery("a-1", 100)
	assert.Contains(t, cq, "WHERE run_id = 'a-1' AND status = 'PENDING' SINCE 100 LIMIT 10")
	assert.Contains(t, cq, "blob(nr.blob.chunk.8)")
}

// ---------------------------------------------------------------------------
// a fake NRDB for the history queries
// ---------------------------------------------------------------------------

type histRun struct {
	id         string
	startedAt  float64
	timestamp  float64 // event time; startedAt+3 when zero, as in NRDB
	status     string
	evaluators []string
	cfg        string
	noBlob     bool
	cfgFail    bool
}

type histFake struct {
	t  *testing.T
	mu sync.Mutex

	runs  []histRun
	calls map[string]int

	failStatus bool
	failEvals  bool
	failRuns   func(call int) bool
}

var (
	reAtMost = regexp.MustCompile(`started_at <= (\d+)`)
	reQuoted = regexp.MustCompile(`'([^']+)'`)
	reRunEq  = regexp.MustCompile(`run_id = '([^']+)'`)
)

func (f *histFake) run(_ context.Context, q string) ([]nrdb.NRDBResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.calls == nil {
		f.calls = map[string]int{}
	}

	// the real NRQL rejects blob() queries that can return more than 20 rows
	if strings.Contains(q, "blob(nr.blob.chunk") && !strings.Contains(q, "LIMIT 10") && !strings.Contains(q, "LIMIT 20") {
		return nil, errors.New("Max value for OFFSET+LIMIT is 20")
	}

	byID := map[string]histRun{}
	for _, r := range f.runs {
		byID[r.id] = r
	}

	switch {
	case strings.Contains(q, "WHERE triggered_by"):
		return f.runsRows(q)
	case strings.Contains(q, "latest(status)"):
		return f.statusRows(q, byID)
	case strings.Contains(q, "uniques(metric_name"):
		return f.evaluatorRows(q, byID)
	case strings.Contains(q, "blob(nr.blob.chunk"):
		return f.blobRows(q, byID)
	}

	f.t.Fatalf("unexpected query: %s", q)

	return nil, nil
}

// runsRows answers the query that lists the runs, newest event first and cut to the LIMIT, like NRDB.
func (f *histFake) runsRows(q string) ([]nrdb.NRDBResult, error) {
	f.calls["runs"]++
	if f.failRuns != nil && f.failRuns(f.calls["runs"]) {
		return nil, errors.New("nrql unavailable")
	}

	runs := append([]histRun(nil), f.runs...)
	if m := reAtMost.FindStringSubmatch(q); m != nil {
		bound, _ := strconv.ParseFloat(m[1], 64)
		kept := runs[:0]
		for _, r := range runs {
			if r.startedAt <= bound {
				kept = append(kept, r)
			}
		}
		runs = kept
	}
	ts := func(r histRun) float64 {
		if r.timestamp != 0 {
			return r.timestamp
		}

		return r.startedAt + 3
	}
	sort.Slice(runs, func(i, j int) bool { return ts(runs[i]) > ts(runs[j]) })
	if len(runs) > 100 {
		runs = runs[:100]
	}
	var rows []nrdb.NRDBResult
	for _, r := range runs {
		rows = append(rows, nrdb.NRDBResult{"run_id": r.id, "started_at": r.startedAt, "timestamp": ts(r)})
	}

	return rows, nil
}

func (f *histFake) statusRows(q string, byID map[string]histRun) ([]nrdb.NRDBResult, error) {
	f.calls["status"]++
	if f.failStatus {
		return nil, errors.New("status down")
	}
	var rows []nrdb.NRDBResult
	for _, m := range reQuoted.FindAllStringSubmatch(q, -1) {
		if r, ok := byID[m[1]]; ok {
			rows = append(rows, nrdb.NRDBResult{"facet": r.id, "run_id": r.id, "status": r.status})
		}
	}

	return rows, nil
}

func (f *histFake) evaluatorRows(q string, byID map[string]histRun) ([]nrdb.NRDBResult, error) {
	f.calls["evals"]++
	if f.failEvals {
		return nil, errors.New("evaluations down")
	}
	var rows []nrdb.NRDBResult
	for _, m := range reQuoted.FindAllStringSubmatch(q, -1) {
		if r, ok := byID[m[1]]; ok && len(r.evaluators) > 0 {
			names := make([]interface{}, len(r.evaluators))
			for i, e := range r.evaluators {
				names[i] = e
			}
			rows = append(rows, nrdb.NRDBResult{"facet": r.id, "run_id": r.id, "uniques.metric_name": names})
		}
	}

	return rows, nil
}

func (f *histFake) blobRows(q string, byID map[string]histRun) ([]nrdb.NRDBResult, error) {
	f.calls["blob"]++
	m := reRunEq.FindStringSubmatch(q)
	require.NotNil(f.t, m, q)
	r, ok := byID[m[1]]
	if !ok || r.noBlob {
		return nil, nil
	}
	if r.cfgFail {
		return nil, errors.New("blob query failed")
	}

	return []nrdb.NRDBResult{blobRow("blob-"+r.id, "gzip", 1, gzipB64(f.t, r.cfg))}, nil
}

func cfgFor(model string, label string, vars ...string) string {
	values := []string{}
	for _, v := range vars {
		values = append(values, fmt.Sprintf(`{"name":%q,"value":"SECRET-VALUE"}`, v))
	}

	return fmt.Sprintf(`{"variations":[{"variationId":"v1","labelName":%q,"modelId":%q,"messages":[{"role":"USER","content":"hi"}]}],"inputs":[{"values":[%s]}]}`,
		label, model, strings.Join(values, ","))
}

func makeRuns(n int, modelFor func(i int) string) []histRun {
	runs := make([]histRun, n)
	for i := range runs {
		runs[i] = histRun{
			id:        fmt.Sprintf("run-%04d", i),
			startedAt: float64(1_796_000_000_000 + (n-i)*1000), // run-0000 is the newest
			status:    "SUCCESS",
			cfg:       cfgFor(modelFor(i), "Variant A", "topic"),
		}
	}

	return runs
}

func histOpts(limit int) (playgroundHistoryOptions, *bytes.Buffer) {
	var buf bytes.Buffer

	return playgroundHistoryOptions{since: "30 days ago", limit: limit, progress: &buf}, &buf
}

func ids(runs []playgroundHistoryRun) []string {
	out := make([]string, len(runs))
	for i, r := range runs {
		out[i] = r.RunID
	}

	return out
}

// ---------------------------------------------------------------------------
// listPlaygroundHistory
// ---------------------------------------------------------------------------

func TestHistoryOneRunInFull(t *testing.T) {
	f := &histFake{t: t, runs: []histRun{{
		id: "run-a", startedAt: 1796028278871, status: "SUCCESS",
		evaluators: []string{"ANSWER_RELEVANCY", "MICROSOFT FOUNDRY EVALUATOR"},
		cfg:        cfgFor("gpt-4o", "Variant A", "topic", "tone"),
	}}}
	opts, progress := histOpts(30)

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	require.Len(t, got, 1)

	assert.Equal(t, playgroundHistoryRun{
		RunID:      "run-a",
		StartedAt:  "2026-11-30T08:44:38Z",
		Status:     "SUCCESS",
		Variants:   []playgroundHistoryVariant{{"Variant A", "gpt-4o"}},
		Evaluators: []string{"Answer relevancy", "MICROSOFT FOUNDRY EVALUATOR"},
		Variables:  []string{"topic", "tone"},
	}, got[0])
	assert.Empty(t, progress.String())

	out, err := json.Marshal(got)
	require.NoError(t, err)
	assert.NotContains(t, string(out), "SECRET-VALUE", "variable values are never printed")
}

func TestHistoryEmptyListIsAnEmptyArray(t *testing.T) {
	f := &histFake{t: t}
	opts, _ := histOpts(30)

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	require.NotNil(t, got)

	out, _ := json.Marshal(got)
	assert.Equal(t, "[]", string(out))
}

func TestHistoryNewestFirstAndLimit(t *testing.T) {
	f := &histFake{t: t, runs: makeRuns(250, func(int) string { return "gpt-4o" })}
	opts, _ := histOpts(30)

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	require.Len(t, got, 30)
	assert.Equal(t, "run-0000", got[0].RunID)
	assert.Equal(t, "run-0029", got[29].RunID)
	assert.True(t, sort.SliceIsSorted(got, func(i, j int) bool { return got[i].StartedAt > got[j].StartedAt }))

	assert.Equal(t, 1, f.calls["runs"], "one page is enough")
	assert.Equal(t, 30, f.calls["blob"], "configs are read only for the runs that are listed")
	assert.Equal(t, 1, f.calls["status"])
	assert.Equal(t, 1, f.calls["evals"])
}

func TestHistoryLimitSmallerThanOneChunk(t *testing.T) {
	f := &histFake{t: t, runs: makeRuns(50, func(int) string { return "gpt-4o" })}
	opts, _ := histOpts(3)

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.Equal(t, []string{"run-0000", "run-0001", "run-0002"}, ids(got))
	assert.Equal(t, 3, f.calls["blob"])
}

func TestHistoryFewerRunsThanTheLimit(t *testing.T) {
	f := &histFake{t: t, runs: makeRuns(7, func(int) string { return "gpt-4o" })}
	opts, _ := histOpts(30)

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.Len(t, got, 7)
	assert.Equal(t, 1, f.calls["runs"])
}

func TestHistoryPagesThroughMoreThanOnePage(t *testing.T) {
	// 100 per page; asking for 100 of 250 from an unfiltered list needs one page,
	// but a limit over a page is not possible, so check the paging with a filter below.
	f := &histFake{t: t, runs: makeRuns(250, func(int) string { return "gpt-4o" })}
	opts, _ := histOpts(100)

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.Len(t, got, 100)
	assert.Equal(t, 1, f.calls["runs"])
}

func TestHistoryModelFilterIsAppliedBeforeTheLimit(t *testing.T) {
	// the rare model is used by runs 0, 90 and 180: they sit on three different pages
	f := &histFake{t: t, runs: makeRuns(250, func(i int) string {
		if i%90 == 0 {
			return "rare-model"
		}

		return "gpt-4o"
	})}
	opts, progress := histOpts(3)
	opts.models = []string{"RARE-model"} // case does not matter

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.Equal(t, []string{"run-0000", "run-0090", "run-0180"}, ids(got), "3 matches even though only the first 30 newest runs would give 1")
	assert.GreaterOrEqual(t, f.calls["runs"], 2, "older pages were read")
	assert.Empty(t, progress.String())
}

func TestHistoryModelFilterStopsWhenRunsRunOut(t *testing.T) {
	f := &histFake{t: t, runs: makeRuns(40, func(i int) string {
		if i == 5 {
			return "rare"
		}

		return "gpt-4o"
	})}
	opts, progress := histOpts(10)
	opts.models = []string{"rare"}

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.Equal(t, []string{"run-0005"}, ids(got))
	assert.Equal(t, 40, f.calls["blob"])
	assert.Empty(t, progress.String(), "nothing to warn about: all runs were checked")
}

func TestHistoryModelFilterStopsAtTheInspectionCap(t *testing.T) {
	f := &histFake{t: t, runs: makeRuns(450, func(int) string { return "gpt-4o" })}
	opts, progress := histOpts(5)
	opts.models = []string{"no-such-model"}

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Equal(t, playgroundHistoryMaxInspected, f.calls["blob"], "no more than 200 runs are checked")
	assert.Contains(t, progress.String(), "checked 200 runs and found 0 of the 5 requested")
}

func TestHistoryVariantWithAnyMatchingModelCounts(t *testing.T) {
	two := `{"variations":[{"variationId":"v1","labelName":"A","modelId":"gpt-4o"},{"variationId":"v2","labelName":"B","modelId":"claude-x"}],"inputs":[]}`
	f := &histFake{t: t, runs: []histRun{
		{id: "run-a", startedAt: 3000, status: "SUCCESS", cfg: two},
		{id: "run-b", startedAt: 2000, status: "SUCCESS", cfg: cfgFor("gpt-4o", "A")},
	}}
	opts, _ := histOpts(10)
	opts.models = []string{"claude-x", "other"}

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.Equal(t, []string{"run-a"}, ids(got))
	assert.Len(t, got[0].Variants, 2, "all variants are shown, not only the matching one")
}

func TestHistoryEvaluatorFilter(t *testing.T) {
	f := &histFake{t: t, runs: []histRun{
		{id: "run-a", startedAt: 4000, status: "SUCCESS", cfg: cfgFor("m", "A"), evaluators: []string{"TOXICITY", "ANSWER_RELEVANCY"}},
		{id: "run-b", startedAt: 3000, status: "SUCCESS", cfg: cfgFor("m", "A"), evaluators: []string{"MICROSOFT FOUNDRY EVALUATOR"}},
		{id: "run-c", startedAt: 2000, status: "SUCCESS", cfg: cfgFor("m", "A")},
		{id: "run-d", startedAt: 1000, status: "SUCCESS", cfg: cfgFor("m", "A"), evaluators: []string{"BIAS"}},
	}}

	cases := []struct {
		name   string
		filter []string
		want   []string
	}{
		{"stored name", []string{"TOXICITY"}, []string{"run-a"}},
		{"label, any case", []string{"toxicity"}, []string{"run-a"}},
		{"label with a space", []string{"answer relevancy"}, []string{"run-a"}},
		{"stored name with underscore", []string{"answer_relevancy"}, []string{"run-a"}},
		{"custom name", []string{"microsoft foundry evaluator"}, []string{"run-b"}},
		{"several", []string{"bias", "microsoft foundry evaluator"}, []string{"run-b", "run-d"}},
		{"none match", []string{"nope"}, []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts, _ := histOpts(10)
			opts.evaluators = c.filter
			got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
			require.NoError(t, err)
			assert.Equal(t, c.want, ids(got))
		})
	}
}

func TestHistoryModelAndEvaluatorFiltersTogether(t *testing.T) {
	f := &histFake{t: t, runs: []histRun{
		{id: "run-a", startedAt: 3000, status: "SUCCESS", cfg: cfgFor("gpt-4o", "A"), evaluators: []string{"TOXICITY"}},
		{id: "run-b", startedAt: 2000, status: "SUCCESS", cfg: cfgFor("claude", "A"), evaluators: []string{"TOXICITY"}},
		{id: "run-c", startedAt: 1000, status: "SUCCESS", cfg: cfgFor("gpt-4o", "A"), evaluators: []string{"BIAS"}},
	}}
	opts, _ := histOpts(10)
	opts.models = []string{"gpt-4o"}
	opts.evaluators = []string{"toxicity"}

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.Equal(t, []string{"run-a"}, ids(got))
}

func TestHistoryStatusIsTheLatestOne(t *testing.T) {
	f := &histFake{t: t, runs: []histRun{
		{id: "run-a", startedAt: 3000, status: "SUCCESS", cfg: cfgFor("m", "A")},
		{id: "run-b", startedAt: 2000, status: "FAILED", cfg: cfgFor("m", "A")},
		{id: "run-c", startedAt: 1000, status: "", cfg: cfgFor("m", "A")}, // no status row: only the start event exists
	}}
	opts, _ := histOpts(10)

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.Equal(t, []string{"SUCCESS", "FAILED", "PENDING"}, []string{got[0].Status, got[1].Status, got[2].Status})
}

func TestHistoryFailuresOfTheDetailQueriesAreNotFatal(t *testing.T) {
	runs := []histRun{{id: "run-a", startedAt: 3000, status: "SUCCESS", cfg: cfgFor("m", "A", "v"), evaluators: []string{"BIAS"}}}

	t.Run("status", func(t *testing.T) {
		f := &histFake{t: t, runs: runs, failStatus: true}
		opts, progress := histOpts(10)
		got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
		require.NoError(t, err)
		assert.Equal(t, playgroundHistoryStatusUnknown, got[0].Status)
		assert.Equal(t, []string{"Bias"}, got[0].Evaluators)
		assert.Contains(t, progress.String(), "could not read the run statuses")
	})

	t.Run("evaluators", func(t *testing.T) {
		f := &histFake{t: t, runs: runs, failEvals: true}
		opts, progress := histOpts(10)
		got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
		require.NoError(t, err)
		assert.Equal(t, []string{}, got[0].Evaluators)
		assert.Equal(t, "SUCCESS", got[0].Status)
		assert.Contains(t, progress.String(), "could not read the evaluators")
	})

	t.Run("evaluators while --evaluator is used is an error", func(t *testing.T) {
		f := &histFake{t: t, runs: runs, failEvals: true}
		opts, _ := histOpts(10)
		opts.evaluators = []string{"bias"}
		_, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
		assert.ErrorContains(t, err, "--evaluator")
	})

	t.Run("a config that cannot be read", func(t *testing.T) {
		bad := []histRun{
			{id: "run-a", startedAt: 3000, status: "SUCCESS", cfg: cfgFor("m", "A", "v"), cfgFail: true},
			{id: "run-b", startedAt: 2000, status: "SUCCESS", cfg: cfgFor("m", "B", "v")},
		}
		f := &histFake{t: t, runs: bad}
		opts, progress := histOpts(10)
		got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
		require.NoError(t, err)
		require.Len(t, got, 2, "the run is still listed")
		assert.Equal(t, []playgroundHistoryVariant{}, got[0].Variants)
		assert.Equal(t, []string{}, got[0].Variables)
		assert.Equal(t, "run-a", got[0].RunID)
		assert.Equal(t, "B", got[1].Variants[0].Label)
		assert.Contains(t, progress.String(), "1 run(s)")
	})

	t.Run("a config that is garbage", func(t *testing.T) {
		f := &histFake{t: t, runs: []histRun{{id: "run-a", startedAt: 3000, status: "SUCCESS", cfg: "not json"}}}
		opts, progress := histOpts(10)
		got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Contains(t, progress.String(), "not valid JSON")
	})

	t.Run("a run without a stored config", func(t *testing.T) {
		f := &histFake{t: t, runs: []histRun{{id: "run-a", startedAt: 3000, status: "SUCCESS", noBlob: true}}}
		opts, progress := histOpts(10)
		got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, []playgroundHistoryVariant{}, got[0].Variants)
		assert.Empty(t, progress.String(), "an absent config is not an error")
	})
}

func TestHistoryModelFilterSkipsRunsWhoseConfigCannotBeRead(t *testing.T) {
	f := &histFake{t: t, runs: []histRun{
		{id: "run-a", startedAt: 3000, status: "SUCCESS", cfg: cfgFor("gpt-4o", "A"), cfgFail: true},
		{id: "run-b", startedAt: 2000, status: "SUCCESS", cfg: cfgFor("gpt-4o", "A")},
	}}
	opts, progress := histOpts(10)
	opts.models = []string{"gpt-4o"}

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.Equal(t, []string{"run-b"}, ids(got))
	assert.Contains(t, progress.String(), "could not read the stored config")
	assert.Contains(t, progress.String(), "left out of the --model results", "the warning says the run was dropped, not just empty")
}

func TestHistoryConfigFailureWithoutModelFilterKeepsTheRun(t *testing.T) {
	f := &histFake{t: t, runs: []histRun{
		{id: "run-a", startedAt: 3000, status: "SUCCESS", cfg: cfgFor("gpt-4o", "A"), cfgFail: true},
	}}
	opts, progress := histOpts(10)

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.Equal(t, []string{"run-a"}, ids(got))
	assert.Contains(t, progress.String(), "their variants and variables are empty")
	assert.NotContains(t, progress.String(), "--model")
}

func TestHistoryTheRunListQueryFailing(t *testing.T) {
	f := &histFake{t: t, runs: makeRuns(5, func(int) string { return "m" }), failRuns: func(int) bool { return true }}
	opts, _ := histOpts(10)

	_, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	assert.ErrorContains(t, err, "failed to list the playground runs")
	assert.ErrorContains(t, err, "nrql unavailable")
}

func TestHistorySecondPageFailingIsAnError(t *testing.T) {
	f := &histFake{t: t, runs: makeRuns(250, func(int) string { return "gpt-4o" }),
		failRuns: func(call int) bool { return call >= 2 }}
	opts, _ := histOpts(5)
	opts.models = []string{"nothing"}

	_, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	assert.Error(t, err)
}

func TestHistoryRunsWithUnsafeIDsAreIgnored(t *testing.T) {
	f := &histFake{t: t, runs: []histRun{
		{id: "run-a", startedAt: 3000, status: "SUCCESS", cfg: cfgFor("m", "A")},
		{id: "x') OR 1=1 --", startedAt: 2000, status: "SUCCESS", cfg: cfgFor("m", "A")},
		{id: "", startedAt: 1000, status: "SUCCESS", cfg: cfgFor("m", "A")},
	}}
	opts, _ := histOpts(10)

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.Equal(t, []string{"run-a"}, ids(got))
}

func TestHistoryCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	f := &histFake{t: t, runs: makeRuns(5, func(int) string { return "m" })}
	opts, _ := histOpts(10)
	nrql := func(c context.Context, q string) ([]nrdb.NRDBResult, error) {
		if err := c.Err(); err != nil {
			return nil, err
		}

		return f.run(c, q)
	}

	_, err := listPlaygroundHistory(ctx, nrql, 1, opts)
	assert.Error(t, err)
}

func TestHistoryDuplicateRowsForOneRun(t *testing.T) {
	// a run can have more than one PENDING row (retried write): it is listed once, with its earliest start
	rows := []nrdb.NRDBResult{
		{"run_id": "run-a", "started_at": float64(5000)},
		{"run_id": "run-a", "started_at": float64(4000)},
		{"run_id": "run-b", "timestamp": float64(3000)}, // no started_at: the timestamp is used
		{"run_id": "run-c"}, // no time at all: skipped
	}
	nrql := func(context.Context, string) ([]nrdb.NRDBResult, error) { return rows, nil }

	got, n, err := fetchHistoryPage(context.Background(), nrql, 1, "30 days ago", nil)
	require.NoError(t, err)
	assert.Equal(t, 4, n)
	assert.Equal(t, []playgroundHistoryCandidate{{"run-a", 4000}, {"run-b", 3000}}, got)
}

func TestHistoryConfigReadsRunInParallelWithoutRaces(t *testing.T) {
	f := &histFake{t: t, runs: makeRuns(100, func(i int) string { return "m" + strconv.Itoa(i%3) })}
	opts, _ := histOpts(100)

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	require.Len(t, got, 100)
	for i, r := range got {
		assert.Equal(t, "m"+strconv.Itoa(i%3), r.Variants[0].Model, "details belong to the right run: %s", r.RunID)
	}
}

// ---------------------------------------------------------------------------
// the command
// ---------------------------------------------------------------------------

func TestAIMonitoringPlaygroundHistoryCommand(t *testing.T) {
	assert.Equal(t, "history", cmdPlaygroundHistory.Name())
	assert.Equal(t, cmdPlayground, cmdPlaygroundHistory.Parent())

	testcobra.CheckCobraMetadata(t, cmdPlaygroundHistory)

	assert.Equal(t, "30 days ago", cmdPlaygroundHistory.Flag("since").DefValue)
	assert.Equal(t, "30", cmdPlaygroundHistory.Flag("limit").DefValue)
	assert.NotNil(t, cmdPlaygroundHistory.Flag("model"))
	assert.NotNil(t, cmdPlaygroundHistory.Flag("evaluator"))
}

func TestRunPlaygroundHistoryRejectsBadInputBeforeAnyRequest(t *testing.T) {
	_, err := runPlaygroundHistory(context.Background(), "yesterday", 30, nil, nil)
	assert.ErrorContains(t, err, "invalid --since")

	_, err = runPlaygroundHistory(context.Background(), "7d", 0, nil, nil)
	assert.ErrorContains(t, err, "invalid --limit")

	_, err = runPlaygroundHistory(context.Background(), "7d", 101, nil, nil)
	assert.ErrorContains(t, err, "invalid --limit")
}

func TestHistoryRunOnThePageBoundaryIsNotLost(t *testing.T) {
	// NRDB cuts a page by event timestamp, but the next page starts from started_at,
	// and the two differ by a few milliseconds. run-0100 started 5ms after run-0099
	// yet its event was written first, so it is cut from page 1 and must be found on page 2.
	runs := makeRuns(150, func(i int) string {
		if i == 0 || i == 100 {
			return "wanted"
		}

		return "other"
	})
	runs[100].startedAt = runs[99].startedAt + 5
	runs[100].timestamp = runs[99].startedAt + 2 // older event than run-0099's (startedAt+3)

	f := &histFake{t: t, runs: runs}
	opts, _ := histOpts(5)
	opts.models = []string{"wanted"}

	got, err := listPlaygroundHistory(context.Background(), f.run, 1, opts)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"run-0000", "run-0100"}, ids(got))
	assert.GreaterOrEqual(t, f.calls["runs"], 2)
}
