package rules

import (
	"testing"
)

func TestTrickPoints(t *testing.T) {
	tests := []struct {
		name  string
		cards []Card
		want  int
	}{
		{"empty", nil, 0},
		{"no points", []Card{{Rank: R2}, {Rank: R3}}, 0},
		{"single 5", []Card{{Rank: R5}}, 5},
		{"single 10", []Card{{Rank: R10}}, 10},
		{"single K", []Card{{Rank: RK}}, 10},
		{"5+10+K", []Card{{Rank: R5}, {Rank: R10}, {Rank: RK}}, 25},
		{"A not worth points", []Card{{Rank: RA}}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TrickPoints(tt.cards)
			if got != tt.want {
				t.Errorf("TrickPoints() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDigMultiplier(t *testing.T) {
	tests := []struct {
		name    string
		winType BlockType
		want    int
	}{
		{"single", BlockSingle, 1},
		{"pair", BlockPair, 2},
		{"tractor", BlockTractor, 4},
		{"unknown", BlockType("unknown"), 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DigMultiplierByWinnerMove(tt.winType)
			if got != tt.want {
				t.Errorf("DigMultiplierByWinnerMove() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestAddRank(t *testing.T) {
	tests := []struct {
		name  string
		rank  Rank
		delta int
		want  Rank
	}{
		{"R2+1", R2, 1, R3},
		{"R3+2", R3, 2, R5},
		{"RA+1 wraps", RA, 1, R2},
		{"R2+0", R2, 0, R2},
		{"RPending+1", RPending, 1, R2},
		{"RBJ+1", RBJ, 1, R2},
		{"RSJ+1", RSJ, 1, R2},
		{"negative delta ignored", R5, -1, R5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AddRank(tt.rank, tt.delta)
			if got != tt.want {
				t.Errorf("AddRank(%s, %d) = %s, want %s", tt.rank, tt.delta, got, tt.want)
			}
		})
	}
}

func TestRankBaseValue(t *testing.T) {
	if R2.BaseValue() != 2 {
		t.Errorf("R2.BaseValue() = %d, want 2", R2.BaseValue())
	}
	if RA.BaseValue() != 14 {
		t.Errorf("RA.BaseValue() = %d, want 14", RA.BaseValue())
	}
	if RBJ.BaseValue() != 16 {
		t.Errorf("RBJ.BaseValue() = %d, want 16", RBJ.BaseValue())
	}
	if RSJ.BaseValue() != 15 {
		t.Errorf("RSJ.BaseValue() = %d, want 15", RSJ.BaseValue())
	}
}
