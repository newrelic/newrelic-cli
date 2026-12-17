//go:build unit

package aimonitoring

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/newrelic/newrelic-cli/internal/testcobra"
	"github.com/newrelic/newrelic-client-go/v2/pkg/aimonitoring"
)

func TestAIMonitoringDatasetCreateCSV(t *testing.T) {
	assert.Equal(t, "create-csv", cmdDatasetCreateCSV.Name())

	testcobra.CheckCobraMetadata(t, cmdDatasetCreateCSV)
	testcobra.CheckCobraRequiredFlags(t, cmdDatasetCreateCSV, []string{"name", "mode", "file", "input-cols"})
}

func writeCSVFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data.csv")
	require.NoError(t, os.WriteFile(path, []byte(content), 0600))
	return path
}

func textMapping(inputKeys ...string) aimonitoring.AimDatasetCsvMappingInput {
	return aimonitoring.AimDatasetCsvMappingInput{Mode: aimonitoring.AimDatasetCsvModeTypes.TEXT, InputKeys: inputKeys}
}

func singleTurnMapping(inputKeys ...string) aimonitoring.AimDatasetCsvMappingInput {
	return aimonitoring.AimDatasetCsvMappingInput{Mode: aimonitoring.AimDatasetCsvModeTypes.SINGLE_TURN, InputKeys: inputKeys}
}

func TestCreateDatasetFromCSV(t *testing.T) {
	file := writeCSVFile(t, "\xef\xbb\xbfquestion,answer,ctx\nWhat is APM?,Monitoring,docs\n")
	requests := stubNerdGraph(t, http.StatusOK, graphQLDataBody(map[string]interface{}{
		"aimDatasetCreateFromCsv": map[string]string{"datasetId": testDatasetID, "versionId": "v1"},
	}))

	mapping := textMapping("question")
	mapping.ExpectedKey = "answer"
	mapping.ContextKey = "ctx"

	got, err := createDatasetFromCSV(123, "My Dataset", file, "desc", mapping)
	require.NoError(t, err)
	assert.Equal(t, &aimonitoring.AimDatasetCreateResult{DatasetId: testDatasetID, VersionId: "v1"}, got)

	require.Len(t, *requests, 1)
	assert.Equal(t, map[string]interface{}{
		"name":        "My Dataset",
		"description": "desc",
		"csv":         "question,answer,ctx\nWhat is APM?,Monitoring,docs\n",
		"scope":       map[string]interface{}{"id": "123", "type": "ACCOUNT"},
		"mapping": map[string]interface{}{
			"mode":                "TEXT",
			"inputKeys":           []interface{}{"question"},
			"expectedKey":         "answer",
			"contextKey":          "ctx",
			"additionalFieldKeys": nil,
		},
	}, requestInput(t, (*requests)[0], "dataset"))
}

func TestCheckCSVColumns_NamesWithSpacesMatchExactly(t *testing.T) {
	data := []byte("user question,product name\nhow?,APM\n")

	require.NoError(t, checkCSVColumns(data, singleTurnMapping("user question", "product name")))
	assert.ErrorContains(t, checkCSVColumns(data, singleTurnMapping(" product name")), `" product name"`)
}

func TestCreateDatasetFromCSV_InvalidInputMakesNoRequest(t *testing.T) {
	cases := map[string]struct {
		mapping aimonitoring.AimDatasetCsvMappingInput
		content string
		errText string
	}{
		"bad mode":            {aimonitoring.AimDatasetCsvMappingInput{Mode: "MULTI_TURN", InputKeys: []string{"q"}}, "q\nx\n", "--mode"},
		"text multi input":    {textMapping("q", "a"), "q,a\nx,y\n", "exactly one"},
		"empty file":          {textMapping("q"), "", "header"},
		"header only":         {textMapping("q"), "q\n", "no records"},
		"ragged row":          {textMapping("q"), "q,a\nx\n", "parse"},
		"missing input col":   {singleTurnMapping("q", "nope"), "q\nx\n", `"nope"`},
		"missing context col": {aimonitoring.AimDatasetCsvMappingInput{Mode: "TEXT", InputKeys: []string{"q"}, ContextKey: "c"}, "q\nx\n", `"c"`},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			requests := stubNerdGraph(t, http.StatusOK, "{}")

			_, err := createDatasetFromCSV(123, "n", writeCSVFile(t, tc.content), "", tc.mapping)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.errText)
			assert.Empty(t, *requests)
		})
	}
}

func TestCreateDatasetFromCSV_APIErrorPropagates(t *testing.T) {
	stubNerdGraph(t, http.StatusBadRequest, graphQLErrorBody("invalid input"))

	got, err := createDatasetFromCSV(123, "n", writeCSVFile(t, "q\nx\n"), "", textMapping("q"))
	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestCreateDatasetFromCSV_NotEnabledExplainsPreview(t *testing.T) {
	stubNerdGraph(t, http.StatusOK, graphQLErrorBody(`Cannot query field "aimDatasetCreateFromCsv" on type "RootMutationType".`))

	_, err := createDatasetFromCSV(123, "n", writeCSVFile(t, "q\nx\n"), "", textMapping("q"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not enabled for account")
	assert.NotContains(t, err.Error(), "Cannot query field")
}
