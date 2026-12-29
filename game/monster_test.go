package game

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	gomock "github.com/golang/mock/gomock"
	"github.com/renomarx/raylib-poc/lib/assert"
)

func TestMonsterUpdate(t *testing.T) {

	dt := float32(0.01)

	t.Run("running_towards_player", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		game.setPlayer(player)

		monster := NewMonster(rl.NewVector3(-6, 0, 6), 0)
		animatorMock := NewMockAnimator(ctrl)
		monster.animator = animatorMock

		monster.anims = []rl.ModelAnimation{
			{KeyframeCount: 10, Name: [32]uint8{'d', 'a', 'n', 'c', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'d', 'y', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'p', 'u', 'n', 'c', 'h', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'r', 'u', 'n', 'n', 'i', 'n', 'g'}},
		}
		game.addMonster(monster)

		m.EXPECT().IsClear(gomock.Any()).Return(true).AnyTimes()         // No obstacle between monster and player
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), monster.anims[6], float32(1)) // Running

		monster.Update(dt)

		assert.Equal(t, rl.NewVector3(-5.95, 0, 6), monster.Pos)
		assert.Equal(t, false, monster.Dead)
	})

	t.Run("cannot_reach_player_because_too_far_away", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)

		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		game.setPlayer(player)

		monster := NewMonster(rl.NewVector3(-12, 1.2, 6), 0)
		animatorMock := NewMockAnimator(ctrl)
		monster.animator = animatorMock

		monster.anims = []rl.ModelAnimation{
			{KeyframeCount: 10, Name: [32]uint8{'d', 'a', 'n', 'c', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'d', 'y', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'p', 'u', 'n', 'c', 'h', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'r', 'u', 'n', 'n', 'i', 'n', 'g'}},
		}
		game.addMonster(monster)

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), monster.anims[0], float32(1)) // Dancing

		monster.Update(dt)

		assert.Equal(t, rl.NewVector3(-12, 1.2, 6), monster.Pos)
		assert.Equal(t, false, monster.Dead)
	})

	t.Run("cannot_reach_player_because_of_obstacles", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)

		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		game.setPlayer(player)

		monster := NewMonster(rl.NewVector3(-6, 1.2, 6), 0)
		animatorMock := NewMockAnimator(ctrl)
		monster.animator = animatorMock

		monster.anims = []rl.ModelAnimation{
			{KeyframeCount: 10, Name: [32]uint8{'d', 'a', 'n', 'c', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'d', 'y', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'p', 'u', 'n', 'c', 'h', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'r', 'u', 'n', 'n', 'i', 'n', 'g'}},
		}
		game.addMonster(monster)

		m.EXPECT().IsClear(gomock.Any()).Return(true).Times(4) // No obstacle between monster and player
		m.EXPECT().IsClear(gomock.Any()).Return(false).AnyTimes()

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), monster.anims[0], float32(1)) // Dancing

		monster.Update(dt)

		assert.Equal(t, rl.NewVector3(-6, 1.2, 6), monster.Pos)
		assert.Equal(t, false, monster.Dead)
	})

	t.Run("dancing_close_to_the_player", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)

		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		game.setPlayer(player)

		monsterPos := rl.NewVector3(-0.3, 1.2, 0.3)
		monster := NewMonster(monsterPos, 0)
		animatorMock := NewMockAnimator(ctrl)
		monster.animator = animatorMock
		monster.randFloat64 = func() float64 { return 1 } // 0% probability of monster punching

		monster.anims = []rl.ModelAnimation{
			{KeyframeCount: 10, Name: [32]uint8{'d', 'a', 'n', 'c', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'d', 'y', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'p', 'u', 'n', 'c', 'h', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'r', 'u', 'n', 'n', 'i', 'n', 'g'}},
		}
		game.addMonster(monster)

		m.EXPECT().IsClear(gomock.Any()).Return(true).AnyTimes() // No obstacle between monster and player

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), monster.anims[0], float32(1)) // Dancing

		monster.Update(dt)

		assert.Equal(t, monsterPos, monster.Pos) // should not have moved
		assert.Equal(t, false, monster.Dead)
	})

	t.Run("get_punched", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)

		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		player.Punching = true
		game.setPlayer(player)

		monsterPos := rl.NewVector3(-0.3, 1.2, 0.3)
		monster := NewMonster(monsterPos, 0)
		animatorMock := NewMockAnimator(ctrl)
		monster.animator = animatorMock

		monster.anims = []rl.ModelAnimation{
			{KeyframeCount: 10, Name: [32]uint8{'d', 'a', 'n', 'c', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'d', 'y', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'p', 'u', 'n', 'c', 'h', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'r', 'u', 'n', 'n', 'i', 'n', 'g'}},
		}
		game.addMonster(monster)

		m.EXPECT().IsClear(gomock.Any()).Return(true).AnyTimes() // No obstacle between monster and player

		cameraPos := rl.NewVector3(0.8, 0.5, -0.9)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), monster.anims[1], float32(1)) // Dying

		monster.Update(dt)

		assert.Equal(t, monsterPos, monster.Pos) // should not have moved
		assert.Equal(t, true, monster.Dead)
	})

	t.Run("get_not_punched", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)

		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		player.Punching = true
		game.setPlayer(player)

		monsterPos := rl.NewVector3(-0.3, 1.2, 0.3)
		monster := NewMonster(monsterPos, 0)
		animatorMock := NewMockAnimator(ctrl)
		monster.animator = animatorMock
		monster.randFloat64 = func() float64 { return 1 } // 0% probability of monster punching

		monster.anims = []rl.ModelAnimation{
			{KeyframeCount: 10, Name: [32]uint8{'d', 'a', 'n', 'c', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'d', 'y', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'p', 'u', 'n', 'c', 'h', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'r', 'u', 'n', 'n', 'i', 'n', 'g'}},
		}
		game.addMonster(monster)

		m.EXPECT().IsClear(gomock.Any()).Return(true).AnyTimes() // No obstacle between monster and player

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.9) // The player is not looking at the monster
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), monster.anims[0], float32(1)) // Dancing

		monster.Update(dt)

		assert.Equal(t, monsterPos, monster.Pos) // should not have moved
		assert.Equal(t, false, monster.Dead)
	})

	t.Run("punching_close_to_the_player", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)

		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		game.setPlayer(player)

		monsterPos := rl.NewVector3(-0.3, 1.2, 0.3)
		monster := NewMonster(monsterPos, 0)
		animatorMock := NewMockAnimator(ctrl)
		monster.animator = animatorMock
		monster.randFloat64 = func() float64 { return 0 } // 100% probability of punching

		monster.anims = []rl.ModelAnimation{
			{KeyframeCount: 10, Name: [32]uint8{'d', 'a', 'n', 'c', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'d', 'y', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'p', 'u', 'n', 'c', 'h', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'r', 'u', 'n', 'n', 'i', 'n', 'g'}},
		}
		game.addMonster(monster)

		m.EXPECT().IsClear(gomock.Any()).Return(true).AnyTimes() // No obstacle between monster and player

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), monster.anims[5], float32(1)) // Punching

		monster.Update(dt)

		assert.Equal(t, monsterPos, monster.Pos) // should not have moved
		assert.Equal(t, false, monster.Dead)
		assert.Equal(t, false, player.Dead) // the punch just began, the player does not take damage
	})

	t.Run("punches_and_damages_the_player", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)

		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		game.setPlayer(player)

		monsterPos := rl.NewVector3(-0.3, 1.2, 0.3)
		monster := NewMonster(monsterPos, 0)
		animatorMock := NewMockAnimator(ctrl)
		monster.animator = animatorMock
		monster.randFloat64 = func() float64 { return 0 } // 100% probability of punching
		monster.Punching = true
		monster.animCurrentFrame = 4 // Max of the animation, the player takes the damages

		monster.anims = []rl.ModelAnimation{
			{KeyframeCount: 10, Name: [32]uint8{'d', 'a', 'n', 'c', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'d', 'y', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'u', 'n', 'k', 'n', 'o', 'w', 'n'}},
			{KeyframeCount: 10, Name: [32]uint8{'p', 'u', 'n', 'c', 'h', 'i', 'n', 'g'}},
			{KeyframeCount: 10, Name: [32]uint8{'r', 'u', 'n', 'n', 'i', 'n', 'g'}},
		}
		game.addMonster(monster)

		m.EXPECT().IsClear(gomock.Any()).Return(true).AnyTimes() // No obstacle between monster and player

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), monster.anims[5], float32(5)) // Punching

		monster.Update(dt)

		assert.Equal(t, monsterPos, monster.Pos) // should not have moved
		assert.Equal(t, true, player.Dead)       // for now, if the monster punches the player, it dies
		assert.Equal(t, true, monster.Punching)  // the monster finishes punching
	})

}
