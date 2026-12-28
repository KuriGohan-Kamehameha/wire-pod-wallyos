package wirepod_ttr

import "testing"

func TestHasWord(t *testing.T) {
	tests := []struct {
		speech, word string
		want         bool
	}{
		{"eye color red", "red", true},
		{"set your eye color to red.", "red", true},
		{"Red eyes", "red", true},
		{"i'm bored with your eyes", "red", false},
		{"change your eye color", "red", false},
		{"trotzdem augenfarbe", "rot", false},
		{"augenfarbe rot", "rot", true},
		{"màu mắt màu đỏ", "màu đỏ", true},
		{"眼睛颜色红色", "红色", true},
		{"눈 색 빨간색으로", "빨간색", true},
		{"eye color", "", false},
	}
	for _, tt := range tests {
		if got := hasWord(tt.speech, tt.word); got != tt.want {
			t.Errorf("hasWord(%q, %q) = %v, want %v", tt.speech, tt.word, got, tt.want)
		}
	}
}
