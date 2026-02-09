package ingest

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/tamjid/apply/internal/models"
)

type Source interface {
	Name() string
	Fetch(ctx context.Context) ([]models.Job, error)
}

type Runner struct {
	Sources []Source
}

// TODO: Return an error channel instead of a single error.
func (r *Runner) Run(ctx context.Context) ([]models.Job, error) {
	if len(r.Sources) == 0 {
		return nil, errors.New("no sources configured")
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
		all      []models.Job
	)

	for _, src := range r.Sources {
		source := src
		wg.Add(1)
		go func() {
			defer wg.Done()
			jobs, err := source.Fetch(ctx)
			if err != nil {
				mu.Lock()
				wrapped := fmt.Errorf("%s: %w", source.Name(), err)
				if firstErr == nil || (errors.Is(firstErr, ErrRequiresPartnerAPI) && !errors.Is(wrapped, ErrRequiresPartnerAPI)) {
					firstErr = wrapped
				}
				mu.Unlock()
				return
			}
			for i := range jobs {
				EnrichJob(&jobs[i])
			}
			mu.Lock()
			all = append(all, jobs...)
			mu.Unlock()
		}()
	}

	wg.Wait()
	return all, firstErr
}
