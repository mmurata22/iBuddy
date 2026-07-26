// Package matching holds the pure math behind traveler-to-local suggestions.
// Nothing here touches a database or the network, so the scoring logic can
// be unit tested directly with plain struct literals.
package matching

import "sort"

// Weights for the first-pass scoring heuristic. Not derived from data - just
// reasonable defaults to launch with and tune later.
const (
	WeightSharedInterest = 2.0
	WeightSharedLanguage = 3.0
	WeightSameCity       = 5.0
)

// Attributes is the subset of a profile the scoring function needs. It's
// deliberately decoupled from the profiles/users domain types so this
// package has no dependency on them.
type Attributes struct {
	City      string
	Languages map[int64]bool
	Interests map[int64]bool
}

// Score computes a match score between a requester and a candidate. Same
// city is an all-or-nothing bonus; shared interests and shared languages
// each contribute per shared item.
func Score(requester, candidate Attributes) float64 {
	score := 0.0

	if requester.City != "" && requester.City == candidate.City {
		score += WeightSameCity
	}

	score += float64(countShared(requester.Interests, candidate.Interests)) * WeightSharedInterest
	score += float64(countShared(requester.Languages, candidate.Languages)) * WeightSharedLanguage

	return score
}

func countShared(a, b map[int64]bool) int {
	if len(a) > len(b) {
		a, b = b, a
	}
	count := 0
	for k := range a {
		if b[k] {
			count++
		}
	}
	return count
}

// Candidate pairs a candidate's attributes with an identifier the caller
// can use to look up the rest of that candidate's data after ranking.
type Candidate struct {
	UserID     int64
	Attributes Attributes
}

// Suggestion is a scored candidate, as returned by Rank.
type Suggestion struct {
	UserID int64
	Score  float64
}

// Rank scores every candidate against requester and returns them sorted by
// score descending (ties broken by UserID for a deterministic order). A
// topN <= 0 means "no limit, return everyone".
func Rank(requester Attributes, candidates []Candidate, topN int) []Suggestion {
	suggestions := make([]Suggestion, len(candidates))
	for i, c := range candidates {
		suggestions[i] = Suggestion{UserID: c.UserID, Score: Score(requester, c.Attributes)}
	}

	sort.Slice(suggestions, func(i, j int) bool {
		if suggestions[i].Score != suggestions[j].Score {
			return suggestions[i].Score > suggestions[j].Score
		}
		return suggestions[i].UserID < suggestions[j].UserID
	})

	if topN > 0 && len(suggestions) > topN {
		suggestions = suggestions[:topN]
	}

	return suggestions
}
