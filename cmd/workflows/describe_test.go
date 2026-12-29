package workflows

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrettyPrintPipelineListEmptyDoesNotIndexPanic(t *testing.T) {
	assert.PanicsWithValue(t, "exit 1", func() {
		prettyPrintPipelineList([]byte("[]"))
	})
}

func TestWritePipelineListEmpty(t *testing.T) {
	var buf bytes.Buffer
	err := writePipelineList(&buf, []byte("[]"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no pipelines found for workflow")
	assert.Empty(t, buf.String())
}

func TestWritePipelineListValid(t *testing.T) {
	payload := []byte(`[
		{
			"ppl_id": "ppl-123",
			"name": "Build & Test",
			"branch_name": "main",
			"state": "done",
			"created_at": {"seconds": 1700000000}
		}
	]`)

	var buf bytes.Buffer
	err := writePipelineList(&buf, payload)
	require.NoError(t, err)
	out := buf.String()
	assert.Contains(t, out, "Label: main")
	assert.Contains(t, out, "PIPELINE ID")
	assert.Contains(t, out, "ppl-123")
	assert.Contains(t, out, "Build & Test")
	assert.Contains(t, out, "done")
}

func TestWritePipelineListInvalidJSON(t *testing.T) {
	var buf bytes.Buffer
	err := writePipelineList(&buf, []byte("{invalid"))
	require.Error(t, err)
}
