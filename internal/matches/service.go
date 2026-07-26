package matches

import (
	"context"

	"ibuddy/internal/matching"
)

type Suggestion struct {
	UserID      int64
	DisplayName string
	City        string
	Score       float64
}

// Service loads the data the matching algorithm needs and hands it to the
// pure scoring function in internal/matching - all the I/O lives here, all
// the scoring math lives there.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Suggestions(ctx context.Context, requesterID int64, topN int) ([]Suggestion, error) {
	requesterAttrs, err := s.repo.GetProfileAttributes(ctx, requesterID)
	if err != nil {
		return nil, err
	}

	candidates, err := s.repo.ListCandidateLocals(ctx, requesterID)
	if err != nil {
		return nil, err
	}

	byID := make(map[int64]ProfileAttributes, len(candidates))
	scored := make([]matching.Candidate, len(candidates))
	for i, c := range candidates {
		scored[i] = matching.Candidate{UserID: c.UserID, Attributes: toMatchingAttributes(c)}
		byID[c.UserID] = c
	}

	ranked := matching.Rank(toMatchingAttributes(requesterAttrs), scored, topN)

	suggestions := make([]Suggestion, len(ranked))
	for i, r := range ranked {
		c := byID[r.UserID]
		suggestions[i] = Suggestion{UserID: c.UserID, DisplayName: c.DisplayName, City: c.City, Score: r.Score}
	}

	return suggestions, nil
}

func toMatchingAttributes(p ProfileAttributes) matching.Attributes {
	languages := make(map[int64]bool, len(p.LanguageIDs))
	for _, id := range p.LanguageIDs {
		languages[id] = true
	}

	interests := make(map[int64]bool, len(p.InterestIDs))
	for _, id := range p.InterestIDs {
		interests[id] = true
	}

	return matching.Attributes{City: p.City, Languages: languages, Interests: interests}
}
