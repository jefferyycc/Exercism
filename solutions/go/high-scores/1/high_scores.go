package highscores

type HighScores struct {
	scores []int
}

// NewHighScores returns a new HighScores object.
func NewHighScores(scores []int) *HighScores {
	copiedScores := make([]int, len(scores))
	copy(copiedScores, scores)

	return &HighScores{scores: copiedScores}
}

// Scores returns all the scores.
func (s *HighScores) Scores() []int {
	return append([]int(nil), s.scores...)
}

// Latest returns the latest (last) score.
func (s *HighScores) Latest() int {
	if len(s.scores) == 0 {
		return 0
	}
	return s.scores[len(s.scores)-1]
}

// PersonalBest returns the best (highest) score.
func (s *HighScores) PersonalBest() int {
	if len(s.scores) == 0 {
		return 0
	}

	best := s.scores[0]
	for _, score := range s.scores[1:] {
		if score > best {
			best = score
		}
	}
	return best
}

// TopThree returns the top three scores.
func (s *HighScores) TopThree() []int {
	var top [3]int
	count := 0

	for _, score := range s.scores {
		position := 0
		for position < count && top[position] >= score {
			position++
		}
		if position == len(top) {
			continue
		}

		last := count
		if last == len(top) {
			last--
		} else {
			count++
		}
		for i := last; i > position; i-- {
			top[i] = top[i-1]
		}
		top[position] = score
	}

	return append([]int(nil), top[:count]...)
}
