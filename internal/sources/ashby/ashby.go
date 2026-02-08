package ashby

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/tamjid/apply/internal/models"
)

const apiBase = "https://api.ashbyhq.com/posting-api/job-board"

type JobBoard struct {
	Name        string
	CompanyName string
}

type Client struct {
	HTTP      *http.Client
	UserAgent string
	Boards    []JobBoard
}

func NewClient(httpClient *http.Client, boards []JobBoard) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{HTTP: httpClient, Boards: boards}
}

func (c *Client) Name() string {
	return "ashby"
}

type response struct {
	Jobs []job `json:"jobs"`
}

type job struct {
	Title            string `json:"title"`
	Location         string `json:"location"`
	IsRemote         bool   `json:"isRemote"`
	Department       string `json:"department"`
	Team             string `json:"team"`
	EmploymentType   string `json:"employmentType"`
	Description      string `json:"description"`
	DescriptionPlain string `json:"descriptionPlain"`
	JobURL           string `json:"jobUrl"`
	ApplyURL         string `json:"applyUrl"`
	PublishedAt      string `json:"publishedAt"`
}

func (c *Client) Fetch(ctx context.Context) ([]models.Job, error) {
	if len(c.Boards) == 0 {
		return nil, fmt.Errorf("ashby: no job boards configured")
	}

	var all []models.Job
	for _, board := range c.Boards {
		url := fmt.Sprintf("%s/%s?includeCompensation=false", apiBase, board.Name)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
		if err != nil {
			return nil, err
		}
		if c.UserAgent != "" {
			req.Header.Set("User-Agent", c.UserAgent)
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			resp.Body.Close()
			return nil, fmt.Errorf("ashby: status %d", resp.StatusCode)
		}

		var payload response
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			resp.Body.Close()
			return nil, err
		}
		resp.Body.Close()

		company := board.CompanyName
		if company == "" {
			company = board.Name
		}

		for i := range payload.Jobs {
			item := &payload.Jobs[i]
			desc := item.DescriptionPlain
			if desc == "" {
				desc = item.Description
			}
			job := models.Job{
				Source:         "ashby",
				SourceJobID:    sourceID(item),
				URL:            item.JobURL,
				ApplyURL:       item.ApplyURL,
				Title:          item.Title,
				Company:        company,
				Location:       item.Location,
				RemoteType:     remoteType(item.IsRemote, item.Location),
				EmploymentType: item.EmploymentType,
				Description:    desc,
			}
			if posted := parseAshbyTime(item.PublishedAt); posted != nil {
				job.PostedAt = posted
			}
			if job.URL == "" {
				job.URL = job.ApplyURL
			}
			all = append(all, job)
		}
	}

	return all, nil
}

func sourceID(item *job) string {
	if item == nil {
		return ""
	}
	if item.JobURL != "" {
		return item.JobURL
	}
	if item.ApplyURL != "" {
		return item.ApplyURL
	}
	return item.Title + ":" + item.Location
}

func remoteType(isRemote bool, location string) string {
	if isRemote {
		return "remote"
	}
	if location == "" {
		return ""
	}
	if strings.Contains(strings.ToLower(location), "remote") {
		return "remote"
	}
	return ""
}

func parseAshbyTime(value string) *time.Time {
	if value == "" {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil
	}
	t := parsed.UTC()
	return &t
}
