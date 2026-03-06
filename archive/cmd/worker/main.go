package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/tamjid/apply/internal/compliance"
	"github.com/tamjid/apply/internal/config"
	"github.com/tamjid/apply/internal/db"
	"github.com/tamjid/apply/internal/ingest"
	"github.com/tamjid/apply/internal/jobs"
	"github.com/tamjid/apply/internal/models"
	"github.com/tamjid/apply/internal/sources/ashby"
	"github.com/tamjid/apply/internal/sources/greenhouse"
	"github.com/tamjid/apply/internal/sources/indeed"
	"github.com/tamjid/apply/internal/sources/lever"
	"github.com/tamjid/apply/internal/sources/linkedin"
	"github.com/tamjid/apply/internal/sources/remoteok"
)

const sourceFetchTimeout = 20 * time.Second

type jobUpserter interface {
	Upsert(ctx context.Context, job *models.Job) error
}

type ingestionSummary struct {
	ConfiguredSources int
	ApprovedSources   int
	BlockedSources    []string
	PartnerAPISources []string
	FetchedJobs       int
	UpsertedJobs      int
}

func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		log.Printf("worker: %v", err)
	}
}

func run(ctx context.Context) error {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Println("worker: database disabled (DATABASE_URL not set)")
		return nil
	}

	conn, err := db.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}
	defer func() {
		if closeErr := conn.Close(); closeErr != nil {
			log.Printf("worker: database close failed: %v", closeErr)
		}
	}()

	if err := conn.Migrate(ctx); err != nil {
		return fmt.Errorf("database migration failed: %w", err)
	}

	summary, err := runIngestionCycle(ctx, cfg, jobs.NewWithStore(conn.Store()), nil)
	if err != nil {
		return err
	}

	log.Printf(
		"worker: ingestion complete configured_sources=%d approved_sources=%d blocked_sources=%d fetched_jobs=%d upserted_jobs=%d partner_api_warnings=%d",
		summary.ConfiguredSources,
		summary.ApprovedSources,
		len(summary.BlockedSources),
		summary.FetchedJobs,
		summary.UpsertedJobs,
		len(summary.PartnerAPISources),
	)
	if len(summary.BlockedSources) > 0 {
		log.Printf("worker: blocked unapproved sources: %s", strings.Join(summary.BlockedSources, ","))
	}
	if len(summary.PartnerAPISources) > 0 {
		log.Printf("worker: partner API access required: %s", strings.Join(summary.PartnerAPISources, ","))
	}

	return nil
}

func runIngestionCycle(
	ctx context.Context,
	cfg *config.Config,
	sink jobUpserter,
	configuredSources []ingest.Source,
) (ingestionSummary, error) {
	var summary ingestionSummary

	if cfg == nil {
		return summary, errors.New("worker: config is required")
	}
	if sink == nil {
		return summary, errors.New("worker: job upserter is required")
	}
	policy := compliance.New()
	if len(cfg.ApprovedJobSources) > 0 {
		policy = compliance.New(compliance.WithApprovedSources(cfg.ApprovedJobSources))
	}

	sources := configuredSources
	if len(sources) == 0 {
		sources = buildSources(cfg, nil)
	}
	summary.ConfiguredSources = len(sources)
	if len(sources) == 0 {
		return summary, errors.New("worker: no job sources configured")
	}

	approvedSources, blockedSources := filterApprovedSources(policy, sources)
	summary.ApprovedSources = len(approvedSources)
	summary.BlockedSources = blockedSources
	if len(approvedSources) == 0 {
		return summary, errors.New("worker: no approved sources configured")
	}

	runner := ingest.Runner{Sources: approvedSources}
	fetchedJobs, err := runner.Run(ctx)
	if err != nil {
		if errors.Is(err, ingest.ErrRequiresPartnerAPI) {
			if source := sourceNameFromFetchError(err); source != "" {
				summary.PartnerAPISources = append(summary.PartnerAPISources, source)
			}
		} else {
			return summary, fmt.Errorf("worker: ingest run failed: %w", err)
		}
	}

	summary.FetchedJobs = len(fetchedJobs)
	for i := range fetchedJobs {
		if err := sink.Upsert(ctx, &fetchedJobs[i]); err != nil {
			return summary, fmt.Errorf(
				"worker: upsert source=%s source_job_id=%s: %w",
				fetchedJobs[i].Source,
				fetchedJobs[i].SourceJobID,
				err,
			)
		}
		summary.UpsertedJobs++
	}

	return summary, nil
}

func buildSources(cfg *config.Config, httpClient *http.Client) []ingest.Source {
	if cfg == nil {
		return nil
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: sourceFetchTimeout}
	}

	userAgent := strings.TrimSpace(cfg.SourceUserAgent)
	if userAgent == "" {
		userAgent = "apply-worker/1.0"
	}

	sources := make([]ingest.Source, 0, 1+len(cfg.GreenhouseBoards)+len(cfg.LeverSites)+len(cfg.AshbyJobBoards))

	if cfg.RemoteOKEnabled {
		client := remoteok.NewClient(httpClient)
		client.UserAgent = userAgent
		sources = append(sources, client)
	}

	if boards := greenhouseBoards(cfg.GreenhouseBoards); len(boards) > 0 {
		client := greenhouse.NewClient(httpClient, boards)
		client.UserAgent = userAgent
		sources = append(sources, client)
	}

	if sites := leverSites(cfg.LeverSites); len(sites) > 0 {
		client := lever.NewClient(httpClient, sites)
		client.UserAgent = userAgent
		sources = append(sources, client)
	}

	if boards := ashbyBoards(cfg.AshbyJobBoards); len(boards) > 0 {
		client := ashby.NewClient(httpClient, boards)
		client.UserAgent = userAgent
		sources = append(sources, client)
	}

	if key := strings.TrimSpace(cfg.LinkedInPartnerKey); key != "" {
		sources = append(sources, linkedin.NewClient(key))
	}
	if key := strings.TrimSpace(cfg.IndeedPartnerKey); key != "" {
		sources = append(sources, indeed.NewClient(key))
	}

	return sources
}

func greenhouseBoards(raw []string) []greenhouse.Board {
	boards := make([]greenhouse.Board, 0, len(raw))
	for _, token := range raw {
		token = strings.TrimSpace(token)
		if token == "" {
			continue
		}
		boards = append(boards, greenhouse.Board{Token: token})
	}
	return boards
}

func leverSites(raw []string) []lever.Site {
	sites := make([]lever.Site, 0, len(raw))
	for _, slug := range raw {
		slug = strings.TrimSpace(slug)
		if slug == "" {
			continue
		}
		sites = append(sites, lever.Site{Slug: slug})
	}
	return sites
}

func ashbyBoards(raw []string) []ashby.JobBoard {
	boards := make([]ashby.JobBoard, 0, len(raw))
	for _, name := range raw {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		boards = append(boards, ashby.JobBoard{Name: name})
	}
	return boards
}

func filterApprovedSources(policy *compliance.Service, sources []ingest.Source) ([]ingest.Source, []string) {
	if len(sources) == 0 {
		return nil, nil
	}
	approved := make([]ingest.Source, 0, len(sources))
	blockedSet := make(map[string]struct{}, len(sources))
	for _, source := range sources {
		if source == nil {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(source.Name()))
		if name == "" {
			continue
		}
		if policy != nil && !policy.IsSourceApproved(name) {
			blockedSet[name] = struct{}{}
			continue
		}
		approved = append(approved, source)
	}

	blocked := make([]string, 0, len(blockedSet))
	for source := range blockedSet {
		blocked = append(blocked, source)
	}
	sort.Strings(blocked)

	return approved, blocked
}

func sourceNameFromFetchError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	parts := strings.SplitN(msg, ":", 2)
	if len(parts) != 2 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(parts[0]))
}
