package aimonitoring

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/newrelic/newrelic-client-go/v2/pkg/nrdb"
)

const (
	playgroundHistoryDefaultSince = "30 days ago"
	playgroundHistoryDefaultLimit = 30
	playgroundHistoryMaxLimit     = 100

	// Rows read per page of the run list.
	playgroundHistoryPageRows = 100

	// Runs enriched (status, evaluators, config blob) per round.
	playgroundHistoryChunk = 30

	// With --model or --evaluator, at most this many runs are checked before giving up.
	playgroundHistoryMaxInspected = 200

	// Config blobs are read one run at a time, this many in parallel.
	playgroundHistoryConcurrency = 8

	// started_at and the event timestamp differ by a few milliseconds, so the
	// next page overlaps the last one a little. Runs already seen are skipped.
	playgroundHistoryCursorSlackMs = 100

	playgroundHistoryStatusUnknown = "UNKNOWN"
)

// ---------------------------------------------------------------------------
// Output types
// ---------------------------------------------------------------------------

type playgroundHistoryRun struct {
	RunID      string                     `json:"runId"`
	StartedAt  string                     `json:"startedAt"`
	Status     string                     `json:"status"`
	Variants   []playgroundHistoryVariant `json:"variants"`
	Evaluators []string                   `json:"evaluators"`
	Variables  []string                   `json:"variables"`
}

type playgroundHistoryVariant struct {
	Label string `json:"label"`
	Model string `json:"model,omitempty"`
}

type playgroundHistoryOptions struct {
	since      string   // already turned into an NRQL time expression
	limit      int      // 1..playgroundHistoryMaxLimit
	models     []string // empty: no filter
	evaluators []string // empty: no filter

	// Warnings and notes go to stderr; stdout is reserved for the JSON result.
	progress io.Writer
}

func (o playgroundHistoryOptions) progressf(format string, a ...interface{}) {
	if o.progress != nil {
		fmt.Fprintf(o.progress, format+"\n", a...)
	}
}

func (o playgroundHistoryOptions) filtered() bool {
	return len(o.models) > 0 || len(o.evaluators) > 0
}

// ---------------------------------------------------------------------------
// Flag parsing
// ---------------------------------------------------------------------------

var (
	playgroundSinceShort = regexp.MustCompile(`^(\d+)([mhdw])$`)
	playgroundSinceLong  = regexp.MustCompile(`^(\d+) (minute|hour|day|week)s? ago$`)
	playgroundSinceDate  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}([T ]\d{2}:\d{2}(:\d{2}(\.\d+)?)?Z?)?$`)
)

// parsePlaygroundSince turns --since into an NRQL time expression. Only a few
// forms are accepted, so the value can never carry other NRQL into the query.
//
//	30d, 12h, 90m, 2w          7 days ago, "1 hour ago"          2026-11-01, 2026-11-01T10:00:00Z
func parsePlaygroundSince(s string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(s))
	if v == "" {
		v = playgroundHistoryDefaultSince
	}

	unit := map[string]string{"m": "minutes", "h": "hours", "d": "days", "w": "weeks"}

	if m := playgroundSinceShort.FindStringSubmatch(v); m != nil {
		if n, _ := strconv.Atoi(m[1]); n > 0 {
			return fmt.Sprintf("%d %s ago", n, unit[m[2]]), nil
		}
	}
	if m := playgroundSinceLong.FindStringSubmatch(v); m != nil {
		if n, _ := strconv.Atoi(m[1]); n > 0 {
			return fmt.Sprintf("%d %ss ago", n, m[2]), nil
		}
	}
	if playgroundSinceDate.MatchString(strings.TrimSpace(s)) {
		return "'" + strings.TrimSpace(s) + "'", nil
	}

	return "", fmt.Errorf(`invalid --since %q: use for example 7d, 12h, "30 days ago" or 2026-11-01`, s)
}

func parsePlaygroundHistoryLimit(n int) (int, error) {
	if n < 1 || n > playgroundHistoryMaxLimit {
		return 0, fmt.Errorf("invalid --limit %d: use a whole number from 1 to %d", n, playgroundHistoryMaxLimit)
	}

	return n, nil
}

// splitFilterValues cleans the values of --model / --evaluator (comma separated, or the flag repeated).
func splitFilterValues(values []string) []string {
	var out []string

	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			if p := strings.TrimSpace(part); p != "" {
				out = append(out, p)
			}
		}
	}

	return out
}

// ---------------------------------------------------------------------------
// Queries
// ---------------------------------------------------------------------------

func playgroundHistoryRunsQuery(userID int64, since string, startedAtAtMost *int64) string {
	where := fmt.Sprintf("triggered_by = %d AND status = 'PENDING'", userID)
	if startedAtAtMost != nil {
		where += fmt.Sprintf(" AND started_at <= %d", *startedAtAtMost)
	}

	return fmt.Sprintf("SELECT run_id, started_at, timestamp FROM PlaygroundRunHistory WHERE %s SINCE %s LIMIT %d",
		where, since, playgroundHistoryPageRows)
}

// runIDs must already be validated with validatePlaygroundRunID.
func playgroundHistoryInList(runIDs []string) string {
	quoted := make([]string, len(runIDs))
	for i, id := range runIDs {
		quoted[i] = "'" + id + "'"
	}

	return strings.Join(quoted, ", ")
}

func playgroundHistoryStatusQuery(runIDs []string, sinceSeconds int64) string {
	return fmt.Sprintf("SELECT latest(status) AS status FROM PlaygroundRunHistory WHERE run_id IN (%s) FACET run_id SINCE %d LIMIT MAX",
		playgroundHistoryInList(runIDs), sinceSeconds)
}

// The same query the playground UI's run history table uses.
func playgroundHistoryEvaluatorsQuery(runIDs []string, sinceSeconds int64) string {
	return fmt.Sprintf("SELECT uniques(metric_name, 100) FROM PlaygroundCompletionEvaluation WHERE run_id IN (%s) FACET run_id SINCE %d LIMIT MAX",
		playgroundHistoryInList(runIDs), sinceSeconds)
}

func playgroundHistoryConfigQuery(runID string, sinceSeconds int64) string {
	return fmt.Sprintf("SELECT run_id, blob.id, contentEncoding, nr.bundle.index, nr.bundle.count, nr.blob.chunk.count, %s "+
		"FROM PlaygroundRunHistory WHERE run_id = '%s' AND status = 'PENDING' SINCE %d LIMIT 10", blobChunkColumns(), runID, sinceSeconds)
}

// ---------------------------------------------------------------------------
// Evaluator labels (same as the UI)
// ---------------------------------------------------------------------------

var playgroundManagedMetricName = regexp.MustCompile(`^[A-Z][A-Z_]*$`)

// playgroundEvaluatorLabel shows managed evaluators the way the UI does
// (ANSWER_RELEVANCY -> "Answer relevancy"). Custom evaluators keep their name.
func playgroundEvaluatorLabel(metricName string) string {
	if !playgroundManagedMetricName.MatchString(metricName) {
		return metricName
	}

	words := strings.FieldsFunc(metricName, func(r rune) bool { return r == '-' || r == '_' })
	for i, w := range words {
		lower := strings.ToLower(w)
		switch {
		case strings.ToUpper(w) == "PII":
			words[i] = "PII"
		case i == 0:
			words[i] = strings.ToUpper(lower[:1]) + lower[1:]
		default:
			words[i] = lower
		}
	}

	return strings.Join(words, " ")
}

// ---------------------------------------------------------------------------
// Stored config: variants and variable names
// ---------------------------------------------------------------------------

type playgroundHistoryConfig struct {
	Variations []struct {
		VariationID string `json:"variationId"`
		LabelName   string `json:"labelName"`
		ModelID     string `json:"modelId"`
		Messages    []struct {
			Content string `json:"content"`
		} `json:"messages"`
	} `json:"variations"`
	Inputs []struct {
		Values json.RawMessage `json:"values"`
	} `json:"inputs"`
}

var playgroundVariablePattern = regexp.MustCompile(`\{\{([A-Za-z_][\w-]*)\}\}`)

// variableNamesFromConfig returns the names of the input variables, never their values.
// Like the UI: names from the input rows first; when there are none (dataset
// runs), the {{placeholders}} of the saved prompt messages.
func variableNamesFromConfig(cfg playgroundHistoryConfig) []string {
	seen := map[string]bool{}
	names := []string{}

	add := func(n string) {
		if n != "" && !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
	}

	for _, in := range cfg.Inputs {
		if len(in.Values) == 0 {
			continue
		}

		var list []struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(in.Values, &list); err == nil {
			for _, v := range list {
				add(v.Name)
			}

			continue
		}

		// older shape: {"name": "value"}
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(in.Values, &obj); err == nil {
			keys := make([]string, 0, len(obj))
			for k := range obj {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				add(k)
			}
		}
	}

	if len(names) > 0 {
		return names
	}

	for _, v := range cfg.Variations {
		for _, m := range v.Messages {
			for _, match := range playgroundVariablePattern.FindAllStringSubmatch(m.Content, -1) {
				add(match[1])
			}
		}
	}

	return names
}

func variantsFromConfig(cfg playgroundHistoryConfig) []playgroundHistoryVariant {
	variants := make([]playgroundHistoryVariant, 0, len(cfg.Variations))

	for _, v := range cfg.Variations {
		label := v.LabelName
		if label == "" {
			label = v.VariationID
		}
		if label == "" {
			label = "—"
		}
		variants = append(variants, playgroundHistoryVariant{Label: label, Model: v.ModelID})
	}

	return variants
}

// ---------------------------------------------------------------------------
// Enrichment
// ---------------------------------------------------------------------------

type playgroundHistoryCandidate struct {
	runID     string
	startedAt float64 // ms
}

type playgroundHistoryDetails struct {
	status       string
	evaluators   []string // display labels
	rawEvaluator []string // names as stored
	variants     []playgroundHistoryVariant
	variables    []string
	configFailed bool
}

func secondsBefore(ms float64) int64 {
	// Status and evaluation events come after the run started, so a lower bound is enough.
	return int64(ms/1000) - 3600
}

func facetRunID(r nrdb.NRDBResult) string {
	if id := rowString(r, "run_id"); id != "" {
		return id
	}

	return rowString(r, "facet")
}

func fetchHistoryStatuses(ctx context.Context, nrql playgroundNRQLFunc, ids []string, sinceSec int64) (map[string]string, error) {
	rows, err := nrql(ctx, playgroundHistoryStatusQuery(ids, sinceSec))
	if err != nil {
		return nil, err
	}

	out := make(map[string]string, len(rows))
	for _, r := range rows {
		if id := facetRunID(r); id != "" {
			out[id] = rowString(r, "status")
		}
	}

	return out, nil
}

func fetchHistoryEvaluators(ctx context.Context, nrql playgroundNRQLFunc, ids []string, sinceSec int64) (map[string][]string, error) {
	rows, err := nrql(ctx, playgroundHistoryEvaluatorsQuery(ids, sinceSec))
	if err != nil {
		return nil, err
	}

	out := make(map[string][]string, len(rows))
	for _, r := range rows {
		id := facetRunID(r)
		if id == "" {
			continue
		}

		names := []string{}
		switch list := r["uniques.metric_name"].(type) {
		case []interface{}:
			for _, n := range list {
				if s, ok := n.(string); ok && strings.TrimSpace(s) != "" {
					names = append(names, s)
				}
			}
		case string:
			if strings.TrimSpace(list) != "" {
				names = append(names, list)
			}
		}
		out[id] = names
	}

	return out, nil
}

// fetchHistoryConfig reads one run's stored config. A run without a stored
// config gives an empty result and no error.
func fetchHistoryConfig(ctx context.Context, nrql playgroundNRQLFunc, c playgroundHistoryCandidate) (playgroundHistoryConfig, bool, error) {
	var cfg playgroundHistoryConfig

	rows, err := nrql(ctx, playgroundHistoryConfigQuery(c.runID, secondsBefore(c.startedAt)))
	if err != nil {
		return cfg, false, err
	}

	var withBlob []nrdb.NRDBResult
	for _, r := range rows {
		if rowString(r, "blob.id") != "" {
			withBlob = append(withBlob, r)
		}
	}
	if len(withBlob) == 0 {
		return cfg, false, nil
	}

	raw, err := decodeBlobRows(withBlob)
	if err != nil {
		return cfg, false, err
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, false, fmt.Errorf("stored config is not valid JSON: %w", err)
	}

	return cfg, true, nil
}

// fillHistoryStatuses sets the status of every run of the chunk. A failed read leaves the status unknown.
func fillHistoryStatuses(ctx context.Context, nrql playgroundNRQLFunc, chunk []playgroundHistoryCandidate, ids []string, sinceSec int64, details map[string]playgroundHistoryDetails, opts playgroundHistoryOptions) error {
	statuses, err := fetchHistoryStatuses(ctx, nrql, ids, sinceSec)
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case err != nil:
		opts.progressf("warning: could not read the run statuses: %v", err)
	default:
		for _, c := range chunk {
			d := details[c.runID]
			d.status = statuses[c.runID]
			if d.status == "" {
				d.status = "PENDING" // the start event exists, nothing newer yet
			}
			details[c.runID] = d
		}
	}

	return nil
}

// fillHistoryEvaluators sets the evaluators of every run of the chunk. A failed read is only an error when
// --evaluator needs them.
func fillHistoryEvaluators(ctx context.Context, nrql playgroundNRQLFunc, chunk []playgroundHistoryCandidate, ids []string, sinceSec int64, details map[string]playgroundHistoryDetails, opts playgroundHistoryOptions) error {
	evaluators, err := fetchHistoryEvaluators(ctx, nrql, ids, sinceSec)
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case err != nil && len(opts.evaluators) > 0:
		return fmt.Errorf("could not read the evaluators needed for --evaluator: %w", err)
	case err != nil:
		opts.progressf("warning: could not read the evaluators: %v", err)
	default:
		for _, c := range chunk {
			d := details[c.runID]
			d.rawEvaluator = evaluators[c.runID]
			for _, raw := range d.rawEvaluator {
				d.evaluators = append(d.evaluators, playgroundEvaluatorLabel(raw))
			}
			details[c.runID] = d
		}
	}

	return nil
}

// enrichHistoryChunk reads status, evaluators and the config of every run in
// the chunk. Failures leave the fields empty and are reported on stderr; the
// evaluator query failing while --evaluator is used is an error, because the
// filter could not be applied.
func enrichHistoryChunk(ctx context.Context, nrql playgroundNRQLFunc, chunk []playgroundHistoryCandidate, opts playgroundHistoryOptions) (map[string]playgroundHistoryDetails, error) {
	ids := make([]string, len(chunk))
	minStarted := chunk[0].startedAt
	for i, c := range chunk {
		ids[i] = c.runID
		if c.startedAt < minStarted {
			minStarted = c.startedAt
		}
	}
	sinceSec := secondsBefore(minStarted)

	details := make(map[string]playgroundHistoryDetails, len(chunk))
	for _, c := range chunk {
		details[c.runID] = playgroundHistoryDetails{status: playgroundHistoryStatusUnknown}
	}

	if err := fillHistoryStatuses(ctx, nrql, chunk, ids, sinceSec, details, opts); err != nil {
		return nil, err
	}

	if err := fillHistoryEvaluators(ctx, nrql, chunk, ids, sinceSec, details, opts); err != nil {
		return nil, err
	}

	var (
		mu       sync.Mutex
		wg       sync.WaitGroup
		failed   int
		firstErr error
		sem      = make(chan struct{}, playgroundHistoryConcurrency)
	)

	for _, c := range chunk {
		wg.Add(1)
		sem <- struct{}{}

		go func(c playgroundHistoryCandidate) {
			defer wg.Done()
			defer func() { <-sem }()

			cfg, found, cfgErr := fetchHistoryConfig(ctx, nrql, c)

			mu.Lock()
			defer mu.Unlock()

			d := details[c.runID]
			switch {
			case cfgErr != nil:
				d.configFailed = true
				failed++
				if firstErr == nil {
					firstErr = cfgErr
				}
			case found:
				d.variants = variantsFromConfig(cfg)
				d.variables = variableNamesFromConfig(cfg)
			}
			details[c.runID] = d
		}(c)
	}
	wg.Wait()

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if failed > 0 {
		if len(opts.models) > 0 {
			// Without its config a run's model is unknown, so --model cannot match it.
			opts.progressf("warning: could not read the stored config of %d run(s), so they are left out of the --model results: %v", failed, firstErr)
		} else {
			opts.progressf("warning: could not read the stored config of %d run(s), their variants and variables are empty: %v", failed, firstErr)
		}
	}

	return details, nil
}

// ---------------------------------------------------------------------------
// Filters
// ---------------------------------------------------------------------------

func containsFold(list []string, v string) bool {
	for _, s := range list {
		if strings.EqualFold(s, v) {
			return true
		}
	}

	return false
}

// matchesHistoryFilters: a run matches --model when any variant uses one of
// the models, and --evaluator when any of its evaluators has one of the names.
// An evaluator matches by its shown label ("Answer relevancy") or its stored
// name ("ANSWER_RELEVANCY"). Comparison ignores case.
func matchesHistoryFilters(run playgroundHistoryRun, d playgroundHistoryDetails, opts playgroundHistoryOptions) bool {
	if len(opts.models) > 0 {
		hit := false
		for _, v := range run.Variants {
			if containsFold(opts.models, v.Model) {
				hit = true

				break
			}
		}
		if !hit {
			return false
		}
	}

	if len(opts.evaluators) > 0 {
		hit := false
		for i, label := range run.Evaluators {
			if containsFold(opts.evaluators, label) || (i < len(d.rawEvaluator) && containsFold(opts.evaluators, d.rawEvaluator[i])) {
				hit = true

				break
			}
		}
		if !hit {
			return false
		}
	}

	return true
}

// ---------------------------------------------------------------------------
// The history list
// ---------------------------------------------------------------------------

func toHistoryRun(c playgroundHistoryCandidate, d playgroundHistoryDetails) playgroundHistoryRun {
	run := playgroundHistoryRun{
		RunID:      c.runID,
		StartedAt:  time.UnixMilli(int64(c.startedAt)).UTC().Format(time.RFC3339),
		Status:     d.status,
		Variants:   d.variants,
		Evaluators: d.evaluators,
		Variables:  d.variables,
	}
	if run.Variants == nil {
		run.Variants = []playgroundHistoryVariant{}
	}
	if run.Evaluators == nil {
		run.Evaluators = []string{}
	}
	if run.Variables == nil {
		run.Variables = []string{}
	}

	return run
}

// fetchHistoryPage reads one page of the user's runs, newest first.
func fetchHistoryPage(ctx context.Context, nrql playgroundNRQLFunc, userID int64, since string, startedAtAtMost *int64) ([]playgroundHistoryCandidate, int, error) {
	rows, err := nrql(ctx, playgroundHistoryRunsQuery(userID, since, startedAtAtMost))
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list the playground runs: %w", err)
	}

	byRun := map[string]playgroundHistoryCandidate{}
	for _, r := range rows {
		id := rowString(r, "run_id")
		if id == "" || validatePlaygroundRunID(id) != nil {
			continue
		}

		started := rowFloat(r, "started_at")
		if started == nil {
			started = rowFloat(r, "timestamp")
		}
		if started == nil {
			continue
		}

		if prev, ok := byRun[id]; !ok || *started < prev.startedAt {
			byRun[id] = playgroundHistoryCandidate{runID: id, startedAt: *started}
		}
	}

	out := make([]playgroundHistoryCandidate, 0, len(byRun))
	for _, c := range byRun {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].startedAt != out[j].startedAt {
			return out[i].startedAt > out[j].startedAt
		}

		return out[i].runID < out[j].runID
	})

	return out, len(rows), nil
}

// listPlaygroundHistory returns the user's runs, newest first, up to opts.limit.
// With --model or --evaluator the filter is applied before the limit: older
// runs are read until enough matches are found, up to playgroundHistoryMaxInspected runs.
func listPlaygroundHistory(ctx context.Context, nrql playgroundNRQLFunc, userID int64, opts playgroundHistoryOptions) ([]playgroundHistoryRun, error) {
	out := []playgroundHistoryRun{}
	seen := map[string]bool{}
	inspected := 0

	var before *int64

	for {
		page, rowCount, err := fetchHistoryPage(ctx, nrql, userID, opts.since, before)
		if err != nil {
			return nil, err
		}

		var fresh []playgroundHistoryCandidate
		for _, c := range page {
			if !seen[c.runID] {
				seen[c.runID] = true
				fresh = append(fresh, c)
			}
		}

		for start := 0; start < len(fresh) && len(out) < opts.limit; start += playgroundHistoryChunk {
			end := start + playgroundHistoryChunk
			if end > len(fresh) {
				end = len(fresh)
			}
			chunk := fresh[start:end]

			if !opts.filtered() {
				if room := opts.limit - len(out); len(chunk) > room {
					chunk = chunk[:room]
				}
			} else if room := playgroundHistoryMaxInspected - inspected; room <= 0 {
				opts.progressf("note: checked %d runs and found %d of the %d requested; use a shorter --since or a smaller --limit",
					inspected, len(out), opts.limit)

				return out, nil
			} else if len(chunk) > room {
				chunk = chunk[:room]
			}

			details, err := enrichHistoryChunk(ctx, nrql, chunk, opts)
			if err != nil {
				return nil, err
			}
			inspected += len(chunk)

			for _, c := range chunk {
				d := details[c.runID]
				run := toHistoryRun(c, d)

				if opts.filtered() && !matchesHistoryFilters(run, d, opts) {
					continue
				}
				out = append(out, run)
				if len(out) >= opts.limit {
					break
				}
			}
		}

		if len(out) >= opts.limit || rowCount < playgroundHistoryPageRows || len(fresh) == 0 {
			return out, nil
		}

		// Everything on this page was looked at; go on with older runs.
		oldest := page[len(page)-1].startedAt
		next := int64(oldest) + playgroundHistoryCursorSlackMs
		before = &next
	}
}
