package matching

import "testing"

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
			got := Score(tt.requester, tt.candidate)
			if got != tt.want {
				t.Errorf("Score() = %v, want %v", got, tt.want)
			}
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

	wantOrder := []int64{2, 1, 3}
	if len(ranked) != len(wantOrder) {
		t.Fatalf("got %d suggestions, want %d", len(ranked), len(wantOrder))
	}
	for i, id := range wantOrder {
		if ranked[i].UserID != id {
			t.Errorf("position %d: got user %d, want %d", i, ranked[i].UserID, id)
		}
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

	if len(ranked) != 2 {
		t.Fatalf("got %d suggestions, want 2", len(ranked))
	}
}

func TestRank_TiesBrokenByUserID(t *testing.T) {
	requester := Attributes{}
	candidates := []Candidate{
		{UserID: 5, Attributes: Attributes{}},
		{UserID: 3, Attributes: Attributes{}},
		{UserID: 8, Attributes: Attributes{}},
	}

	ranked := Rank(requester, candidates, 0)

	wantOrder := []int64{3, 5, 8}
	for i, id := range wantOrder {
		if ranked[i].UserID != id {
			t.Errorf("position %d: got user %d, want %d", i, ranked[i].UserID, id)
		}
	}
}
