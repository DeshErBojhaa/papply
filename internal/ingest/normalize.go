package ingest

import (
	"strings"
	"time"

	"github.com/tamjid/apply/internal/models"
)

func EnrichJob(job *models.Job) {
	if job == nil {
		return
	}
	job.RequiredPhrases = ExtractRequiredPhrases(job.Description)
	job.IngestedAt = time.Now().UTC()
	if job.RemoteType == "" && strings.Contains(strings.ToLower(job.Location), "remote") {
		job.RemoteType = "remote"
	}
}
