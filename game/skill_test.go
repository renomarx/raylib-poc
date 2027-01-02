package game

import (
	"testing"

	"github.com/renomarx/raylib-poc/lib/assert"
)

func TestSkill(t *testing.T) {

	t.Run("raise_without_raising_level", func(t *testing.T) {
		s := NewSkill(1)

		levelRaised := s.Raise(99)

		assert.Equal(t, false, levelRaised)
		assert.Equal(t, 99, s.TotalXp)
		assert.Equal(t, 99, s.CurrentXp)
		assert.Equal(t, 1, s.Level)
		assert.Equal(t, 1, s.CurrentLevel)
	})

	t.Run("raise_raising_level", func(t *testing.T) {
		s := NewSkill(1)

		levelRaised := s.Raise(125)

		assert.Equal(t, true, levelRaised)
		assert.Equal(t, 125, s.TotalXp)
		assert.Equal(t, 25, s.CurrentXp)
		assert.Equal(t, 2, s.Level)
		assert.Equal(t, 2, s.CurrentLevel)
	})

	t.Run("raise_without_raising_level_then_raising_2_levels_at_once", func(t *testing.T) {
		s := NewSkill(1)

		levelRaised := s.Raise(99)

		assert.Equal(t, false, levelRaised)
		assert.Equal(t, 99, s.TotalXp)
		assert.Equal(t, 99, s.CurrentXp)
		assert.Equal(t, 1, s.Level)
		assert.Equal(t, 1, s.CurrentLevel)

		levelRaised = s.Raise(225)

		assert.Equal(t, true, levelRaised)
		assert.Equal(t, 324, s.TotalXp)
		assert.Equal(t, 24, s.CurrentXp)
		assert.Equal(t, 3, s.Level)
		assert.Equal(t, 3, s.CurrentLevel)
	})

	t.Run("raise_reaching_max_level", func(t *testing.T) {
		s := NewSkill(100)

		levelRaised := s.Raise(10001)

		assert.Equal(t, false, levelRaised)
		assert.Equal(t, 10001, s.TotalXp)
		assert.Equal(t, 1, s.CurrentXp)
		assert.Equal(t, 100, s.Level)
		assert.Equal(t, 100, s.CurrentLevel)
	})

}
