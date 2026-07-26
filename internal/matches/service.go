package matches

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"ibuddy/internal/cache"
	"ibuddy/internal/matching"
)

const (
	suggestionsCacheTTL = 5 * time.Minute
	localsVersionTTL    = 24 * time.Hour
	localsVersionKey    = "matches:locals:version"
)

type Suggestion struct {
	UserID      int64   `json:"user_id"`
	DisplayName string  `json:"display_name"`
	City        string  `json:"city"`
	Score       float64 `json:"score"`
}

// Service loads the data the matching algorithm needs and hands it to the
// pure scoring function in internal/matching - all the I/O lives here, all
// the scoring math lives there. Results are cached per requester for
// suggestionsCacheTTL to avoid recomputing scores on every request.
type Service struct {
	repo  *Repository
	cache cache.Cache
}

func NewService(repo *Repository, c cache.Cache) *Service {
	return &Service{repo: repo, cache: c}
}

func (s *Service) Suggestions(ctx context.Context, requesterID int64, topN int) ([]Suggestion, error) {
	all, err := s.allSuggestions(ctx, requesterID)
	if err != nil {
		return nil, err
	}
	if topN > 0 && len(all) > topN {
		return all[:topN], nil
	}
	return all, nil
}

// allSuggestions computes (or fetches from cache) the full ranked list for
// a requester, unlimited. Truncating to topN happens after this, so a
// single cache entry serves any ?limit= a caller asks for.
func (s *Service) allSuggestions(ctx context.Context, requesterID int64) ([]Suggestion, error) {
	key := s.suggestionsCacheKey(ctx, requesterID)

	if cached, ok := s.getCached(ctx, key); ok {
		return cached, nil
	}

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

	ranked := matching.Rank(toMatchingAttributes(requesterAttrs), scored, 0)

	suggestions := make([]Suggestion, len(ranked))
	for i, r := range ranked {
		c := byID[r.UserID]
		suggestions[i] = Suggestion{UserID: c.UserID, DisplayName: c.DisplayName, City: c.City, Score: r.Score}
	}

	s.setCached(ctx, key, suggestions)

	return suggestions, nil
}

// InvalidateForUser drops a single user's cached suggestions - call this
// when that user (a traveler) updates their own profile, since their
// requester attributes changed.
func (s *Service) InvalidateForUser(ctx context.Context, userID int64) error {
	return s.cache.Delete(ctx, s.suggestionsCacheKey(ctx, userID))
}

// InvalidateLocalCandidates busts every cached suggestions list at once by
// bumping a version number baked into the cache key, rather than tracking
// which travelers have a given local cached. Call this when a local (a
// candidate in the matching algorithm) updates their profile, since that
// could change anyone's scores.
func (s *Service) InvalidateLocalCandidates(ctx context.Context) error {
	next := s.localsVersion(ctx) + 1
	return s.cache.Set(ctx, localsVersionKey, []byte(strconv.FormatInt(next, 10)), localsVersionTTL)
}

func (s *Service) suggestionsCacheKey(ctx context.Context, requesterID int64) string {
	return fmt.Sprintf("matches:suggestions:v%d:%d", s.localsVersion(ctx), requesterID)
}

func (s *Service) localsVersion(ctx context.Context) int64 {
	val, ok, err := s.cache.Get(ctx, localsVersionKey)
	if err != nil {
		log.Printf("matches: read locals version failed, treating as 0: %v", err)
		return 0
	}
	if !ok {
		return 0
	}
	v, err := strconv.ParseInt(string(val), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

func (s *Service) getCached(ctx context.Context, key string) ([]Suggestion, bool) {
	raw, ok, err := s.cache.Get(ctx, key)
	if err != nil {
		log.Printf("matches: cache get failed, recomputing: %v", err)
		return nil, false
	}
	if !ok {
		return nil, false
	}

	var suggestions []Suggestion
	if err := json.Unmarshal(raw, &suggestions); err != nil {
		log.Printf("matches: cache unmarshal failed, recomputing: %v", err)
		return nil, false
	}
	return suggestions, true
}

func (s *Service) setCached(ctx context.Context, key string, suggestions []Suggestion) {
	raw, err := json.Marshal(suggestions)
	if err != nil {
		log.Printf("matches: cache marshal failed: %v", err)
		return
	}
	if err := s.cache.Set(ctx, key, raw, suggestionsCacheTTL); err != nil {
		log.Printf("matches: cache set failed: %v", err)
	}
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
