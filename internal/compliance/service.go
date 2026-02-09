package compliance

import (
	"sort"
	"strings"
)

var defaultApprovedSources = []string{
	"ashby",
	"greenhouse",
	"indeed",
	"lever",
	"linkedin",
	"remoteok",
}

type Service struct {
	approved map[string]struct{}
}

type Option func(*Service)

func WithApprovedSources(sources []string) Option {
	return func(s *Service) {
		if s == nil {
			return
		}
		s.setApproved(sources)
	}
}

func New(opts ...Option) *Service {
	svc := &Service{
		approved: make(map[string]struct{}, len(defaultApprovedSources)),
	}
	svc.setApproved(defaultApprovedSources)
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
}

func DefaultApprovedSources() []string {
	out := make([]string, len(defaultApprovedSources))
	copy(out, defaultApprovedSources)
	sort.Strings(out)
	return out
}

func (s *Service) IsSourceApproved(name string) bool {
	if s == nil {
		return false
	}
	_, ok := s.approved[normalizeSourceName(name)]
	return ok
}

func (s *Service) ApprovedSources() []string {
	if s == nil {
		return nil
	}
	out := make([]string, 0, len(s.approved))
	for name := range s.approved {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func (s *Service) FilterApprovedSourceNames(names []string) (approved, blocked []string) {
	if s == nil {
		return nil, dedupeNormalized(names)
	}

	approved = make([]string, 0, len(names))
	blocked = make([]string, 0, len(names))
	seenApproved := make(map[string]struct{}, len(names))
	seenBlocked := make(map[string]struct{}, len(names))

	for _, name := range names {
		normalized := normalizeSourceName(name)
		if normalized == "" {
			continue
		}
		if s.IsSourceApproved(normalized) {
			if _, ok := seenApproved[normalized]; ok {
				continue
			}
			seenApproved[normalized] = struct{}{}
			approved = append(approved, normalized)
			continue
		}
		if _, ok := seenBlocked[normalized]; ok {
			continue
		}
		seenBlocked[normalized] = struct{}{}
		blocked = append(blocked, normalized)
	}

	sort.Strings(approved)
	sort.Strings(blocked)
	return approved, blocked
}

func (s *Service) setApproved(sources []string) {
	if s == nil {
		return
	}
	s.approved = make(map[string]struct{}, len(sources))
	for _, source := range sources {
		normalized := normalizeSourceName(source)
		if normalized == "" {
			continue
		}
		s.approved[normalized] = struct{}{}
	}
}

func normalizeSourceName(source string) string {
	return strings.ToLower(strings.TrimSpace(source))
}

func dedupeNormalized(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	out := make([]string, 0, len(names))
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		normalized := normalizeSourceName(name)
		if normalized == "" {
			continue
		}
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		out = append(out, normalized)
	}
	sort.Strings(out)
	return out
}
