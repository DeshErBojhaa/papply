package lever

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/tamjid/apply/internal/models"
)

const apiBase = "https://api.lever.co/v0/postings"

type Site struct {
	Slug        string
	CompanyName string
}

type Client struct {
	HTTP      *http.Client
	UserAgent string
	Sites     []Site
}

func NewClient(httpClient *http.Client, sites []Site) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{HTTP: httpClient, Sites: sites}
}

func (c *Client) Name() string {
	return "lever"
}

type posting struct {
	ID               string     `json:"id"`
	Text             string     `json:"text"`
	Description      string     `json:"description"`
	DescriptionPlain string     `json:"descriptionPlain"`
	HostedURL        string     `json:"hostedUrl"`
	ApplyURL         string     `json:"applyUrl"`
	CreatedAt        int64      `json:"createdAt"`
	Categories       categories `json:"categories"`
	Tags             []string   `json:"tags"`
}

type categories struct {
	Location   string `json:"location"`
	Team       string `json:"team"`
	Commitment string `json:"commitment"`
	Level      string `json:"level"`
}

func (c *Client) Fetch(ctx context.Context) ([]models.Job, error) {
	if len(c.Sites) == 0 {
		return nil, fmt.Errorf("lever: no sites configured")
	}

	var all []models.Job
	for _, site := range c.Sites {
		url := fmt.Sprintf("%s/%s?mode=json", apiBase, site.Slug)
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
			return nil, fmt.Errorf("lever: status %d", resp.StatusCode)
		}

		var postings []posting
		if err := json.NewDecoder(resp.Body).Decode(&postings); err != nil {
			resp.Body.Close()
			return nil, err
		}
		resp.Body.Close()

		company := site.CompanyName
		if company == "" {
			company = site.Slug
		}

		for i := range postings {
			item := &postings[i]
			desc := item.DescriptionPlain
			if desc == "" {
				desc = item.Description
			}
			job := models.Job{
				Source:         "lever",
				SourceJobID:    item.ID,
				URL:            item.HostedURL,
				ApplyURL:       item.ApplyURL,
				Title:          item.Text,
				Company:        company,
				Location:       item.Categories.Location,
				EmploymentType: item.Categories.Commitment,
				Seniority:      item.Categories.Level,
				Description:    desc,
				Tags:           item.Tags,
			}
			if item.CreatedAt > 0 {
				t := time.Unix(item.CreatedAt/1000, 0).UTC()
				job.PostedAt = &t
			}
			all = append(all, job)
		}
	}

	return all, nil
}
