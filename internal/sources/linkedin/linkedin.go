package linkedin

import (
	"context"

	"github.com/tamjid/apply/internal/ingest"
	"github.com/tamjid/apply/internal/models"
)

type Client struct {
	PartnerKey string
}

func NewClient(partnerKey string) *Client {
	return &Client{PartnerKey: partnerKey}
}

func (c *Client) Name() string {
	return "linkedin"
}

func (c *Client) Fetch(ctx context.Context) ([]models.Job, error) {
	return nil, ingest.ErrRequiresPartnerAPI
}
