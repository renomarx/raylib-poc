package game

const SkillLevelMax = 100

type Skill struct {
	Level        int
	CurrentLevel int // To allow temporary raise or fall of skill level due to the environment

	CurrentXp int
	TotalXp   int

	xpRaiseRatio int
}

func NewSkill(level int) *Skill {
	return &Skill{
		Level:        level,
		CurrentLevel: level,
		CurrentXp:    0,
		TotalXp:      0,
		xpRaiseRatio: 100,
	}
}

// Raise skill of xp points
// returns true if the skill pass to the next level
func (s *Skill) Raise(xp int) bool {
	xpNecessaryForNextLevel := s.xpRaiseRatio * s.Level

	s.CurrentXp += xp
	s.TotalXp += xp
	if s.CurrentXp > xpNecessaryForNextLevel {
		levelRaised := s.raiseLevel()
		xpRemaining := s.CurrentXp - xpNecessaryForNextLevel
		s.CurrentXp = 0
		// Recursive call in case we pass multiple levels at once
		s.TotalXp -= xpRemaining
		s.Raise(xpRemaining)
		return levelRaised
	}

	return false
}

func (s *Skill) raiseLevel() bool {
	s.Level += 1
	s.CurrentLevel = s.Level
	if s.Level > SkillLevelMax {
		s.Level = SkillLevelMax
		s.CurrentLevel = s.Level
		return false
	}
	return true
}

// GetSkillRatio returns a float between 0 and 1 representing the level ratio compared to level max (1 = level max)
func (s *Skill) GetSkillRatio() float32 {
	return float32(s.CurrentLevel) / SkillLevelMax
}
