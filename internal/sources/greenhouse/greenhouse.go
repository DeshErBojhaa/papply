package greenhouse

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/tamjid/apply/internal/models"
)

const apiBase = "https://boards-api.greenhouse.io/v1/boards"

type Board struct {
	Token       string
	CompanyName string
}

type Client struct {
	HTTP      *http.Client
	UserAgent string
	Boards    []Board
}

func NewClient(httpClient *http.Client, boards []Board) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{HTTP: httpClient, Boards: boards}
}

func (c *Client) Name() string {
	return "greenhouse"
}

type jobsResponse struct {
	Jobs []jobItem `json:"jobs"`
}

type jobItem struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Location    location `json:"location"`
	AbsoluteURL string   `json:"absolute_url"`
	UpdatedAt   string   `json:"updated_at"`
	Content     string   `json:"content"`
	Departments []dept   `json:"departments"`
	Offices     []office `json:"offices"`
}

type location struct {
	Name string `json:"name"`
}

type dept struct {
	Name string `json:"name"`
}

type office struct {
	Name     string `json:"name"`
	Location string `json:"location"`
}

func (c *Client) Fetch(ctx context.Context) ([]models.Job, error) {
	if len(c.Boards) == 0 {
		return nil, fmt.Errorf("greenhouse: no boards configured")
	}

	var all []models.Job
	for _, board := range c.Boards {
		url := fmt.Sprintf("%s/%s/jobs?content=true", apiBase, board.Token)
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
			return nil, fmt.Errorf("greenhouse: status %d", resp.StatusCode)
		}

		var payload jobsResponse
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			resp.Body.Close()
			return nil, err
		}
		resp.Body.Close()

		company := board.CompanyName
		if company == "" {
			company = board.Token
		}

		for i := range payload.Jobs {
			item := &payload.Jobs[i]
			job := models.Job{
				Source:      "greenhouse",
				SourceJobID: fmt.Sprintf("%d", item.ID),
				URL:         item.AbsoluteURL,
				ApplyURL:    item.AbsoluteURL,
				Title:       item.Title,
				Company:     company,
				Location:    resolveLocation(item),
				Description: item.Content,
			}
			if posted := parseGreenhouseTime(item.UpdatedAt); posted != nil {
				job.PostedAt = posted
			}
			all = append(all, job)
		}
	}

	return all, nil
}

func resolveLocation(item *jobItem) string {
	if item == nil {
		return ""
	}
	if item.Location.Name != "" {
		return item.Location.Name
	}
	if len(item.Offices) == 0 {
		return ""
	}
	var parts []string
	for _, office := range item.Offices {
		if office.Name != "" {
			parts = append(parts, office.Name)
		} else if office.Location != "" {
			parts = append(parts, office.Location)
		}
	}
	return strings.Join(parts, " | ")
}

func parseGreenhouseTime(value string) *time.Time {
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
