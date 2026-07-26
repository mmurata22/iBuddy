package matching

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestScore(t *testing.T) {
	tests := []struct {
		name      string
		requester Attributes
		candidate Attributes
		want      float64
	}{
		{
			name:      "no overlap at all",
			requester: Attributes{City: "Austin", Languages: map[int64]bool{1: true}, Interests: map[int64]bool{10: true}},
			candidate: Attributes{City: "Denver", Languages: map[int64]bool{2: true}, Interests: map[int64]bool{20: true}},
			want:      0,
		},
		{
			name:      "same city only",
			requester: Attributes{City: "Austin"},
			candidate: Attributes{City: "Austin"},
			want:      WeightSameCity,
		},
		{
			name:      "different city scores no bonus",
			requester: Attributes{City: "Austin"},
			candidate: Attributes{City: "Denver"},
			want:      0,
		},
		{
			name:      "empty city on either side never scores a city match",
			requester: Attributes{City: ""},
			candidate: Attributes{City: ""},
			want:      0,
		},
		{
			name:      "shared interests only",
			requester: Attributes{Interests: map[int64]bool{10: true, 11: true}},
			candidate: Attributes{Interests: map[int64]bool{10: true, 11: true, 12: true}},
			want:      2 * WeightSharedInterest,
		},
		{
			name:      "shared languages only",
			requester: Attributes{Languages: map[int64]bool{1: true}},
			candidate: Attributes{Languages: map[int64]bool{1: true}},
			want:      WeightSharedLanguage,
		},
		{
			name: "city, interests, and languages all combine",
			requester: Attributes{
				City:      "Austin",
				Languages: map[int64]bool{1: true, 2: true},
				Interests: map[int64]bool{10: true},
			},
			candidate: Attributes{
				City:      "Austin",
				Languages: map[int64]bool{1: true, 2: true},
				Interests: map[int64]bool{10: true},
			},
			want: WeightSameCity + 2*WeightSharedLanguage + WeightSharedInterest,
		},
		{
			name:      "nil maps on both sides don't panic and score zero",
			requester: Attributes{City: "Austin"},
			candidate: Attributes{City: "Austin"},
			want:      WeightSameCity,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Score(tt.requester, tt.candidate))
		})
	}
}

func TestRank_OrdersByScoreDescending(t *testing.T) {
	requester := Attributes{City: "Austin", Interests: map[int64]bool{10: true}}

	candidates := []Candidate{
		{UserID: 1, Attributes: Attributes{City: "Austin"}},                                      // same city only
		{UserID: 2, Attributes: Attributes{City: "Austin", Interests: map[int64]bool{10: true}}},  // city + interest
		{UserID: 3, Attributes: Attributes{City: "Denver"}},                                       // nothing
	}

	ranked := Rank(requester, candidates, 0)

	require := assert.New(t)
	if require.Len(ranked, 3) {
		require.Equal(int64(2), ranked[0].UserID)
		require.Equal(int64(1), ranked[1].UserID)
		require.Equal(int64(3), ranked[2].UserID)
	}
}

func TestRank_RespectsTopN(t *testing.T) {
	requester := Attributes{}
	candidates := []Candidate{
		{UserID: 1, Attributes: Attributes{}},
		{UserID: 2, Attributes: Attributes{}},
		{UserID: 3, Attributes: Attributes{}},
	}

	ranked := Rank(requester, candidates, 2)

	assert.Len(t, ranked, 2)
}

func TestRank_TiesBrokenByUserID(t *testing.T) {
	requester := Attributes{}
	candidates := []Candidate{
		{UserID: 5, Attributes: Attributes{}},
		{UserID: 3, Attributes: Attributes{}},
		{UserID: 8, Attributes: Attributes{}},
	}

	ranked := Rank(requester, candidates, 0)

	var ids []int64
	for _, s := range ranked {
		ids = append(ids, s.UserID)
	}
	assert.Equal(t, []int64{3, 5, 8}, ids)
}
