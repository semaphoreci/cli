package workflows

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
	"time"

	client "github.com/semaphoreci/cli/api/client"
	"github.com/semaphoreci/cli/api/models"
	"github.com/semaphoreci/cli/cmd/utils"
)

func Describe(projectID, wfID string) {
	c := client.NewPipelinesV1AlphaApi()
	body, err := c.ListPplByWfID(projectID, wfID)
	utils.Check(err)

	prettyPrintPipelineList(body)
}

func prettyPrintPipelineList(jsonList []byte) {
	utils.Check(writePipelineList(os.Stdout, jsonList))
}

func writePipelineList(out io.Writer, jsonList []byte) error {
	j := models.PipelinesListV1Alpha{}
	if err := json.Unmarshal(jsonList, &j); err != nil {
		return err
	}

	if len(j) == 0 {
		return fmt.Errorf("no pipelines found for workflow")
	}

	const padding = 3
	w := tabwriter.NewWriter(out, 0, 0, padding, ' ', 0)

	fmt.Fprintf(w, "Label: %s\n\n", j[0].Label)
	fmt.Fprintln(w, "PIPELINE ID\tPIPELINE NAME\tCREATION TIME\tSTATE")

	for _, p := range j {
		createdAt := time.Unix(p.CreatedAt.Seconds, 0).Format("2006-01-02 15:04:05")
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", p.Id, p.Name, createdAt, p.State)
	}

	if err := w.Flush(); err != nil {
		return fmt.Errorf("error flushing when pretty printing workflow: %w", err)
	}

	return nil
}
