package remoteok

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/tamjid/apply/internal/models"
)

const apiURL = "https://remoteok.com/api"

type Client struct {
	HTTP      *http.Client
	UserAgent string
}

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{HTTP: httpClient}
}

func (c *Client) Name() string {
	return "remoteok"
}

type apiItem struct {
	ID          int      `json:"id"`
	Date        string   `json:"date"`
	Epoch       int64    `json:"epoch"`
	Company     string   `json:"company"`
	Position    string   `json:"position"`
	Location    string   `json:"location"`
	Tags        []string `json:"tags"`
	URL         string   `json:"url"`
	ApplyURL    string   `json:"apply_url"`
	Description string   `json:"description"`
	Legal       string   `json:"legal"`
}

func (c *Client) Fetch(ctx context.Context) ([]models.Job, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, http.NoBody)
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
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("remoteok: status %d", resp.StatusCode)
	}

	var items []apiItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, err
	}

	jobs := make([]models.Job, 0, len(items))
	for i := range items {
		item := &items[i]
		if item.ID == 0 || item.Position == "" || item.Company == "" || item.Legal != "" {
			continue
		}
		job := models.Job{
			Source:         "remoteok",
			SourceJobID:    strconv.Itoa(item.ID),
			URL:            item.URL,
			ApplyURL:       item.ApplyURL,
			Title:          item.Position,
			Company:        item.Company,
			Location:       item.Location,
			RemoteType:     "remote",
			Description:    item.Description,
			Tags:           item.Tags,
			EmploymentType: "",
		}
		if job.ApplyURL == "" {
			job.ApplyURL = job.URL
		}
		if postedAt := parseRemoteOKTime(item); postedAt != nil {
			job.PostedAt = postedAt
		}
		jobs = append(jobs, job)
	}

	return jobs, nil
}

func parseRemoteOKTime(item *apiItem) *time.Time {
	if item == nil {
		return nil
	}

	if item.Epoch > 0 {
		t := time.Unix(item.Epoch, 0).UTC()
		return &t
	}
	if item.Date == "" {
		return nil
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, item.Date); err == nil {
			t := parsed.UTC()
			return &t
		}
	}
	return nil
}
