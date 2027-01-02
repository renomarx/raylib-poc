package game

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	gomock "github.com/golang/mock/gomock"
	"github.com/renomarx/raylib-poc/lib/assert"
)

func newTestGame(input Input, cam Camera, m Map) *Game {
	game := NewGame()
	game.Input = input
	game.Camera = cam
	game.mmap = m

	return game
}

func TestPlayerUpdate(t *testing.T) {

	dt := float32(0.1)

	t.Run("idle", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)
		player.Stamina = 99.9

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: pos.X, Y: pos.Y, Z: pos.Z}, player.Pos)
		assert.Equal(t, player.idleAnim[1], player.currentAnim)
		assert.Equal(t, false, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
		assert.EqualFloat(t, 100, player.Stamina)
	})

	t.Run("going_forward_with_half_stamina", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)
		player.Stamina = 50

		newPos := rl.NewVector3(0.5, 0, 0) // Speed is divided by 2

		inputStub.KeysDown = append(inputStub.KeysDown, KeyForward)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: newPos.X, Y: newPos.Y, Z: newPos.Z}, player.Pos)
		assert.Equal(t, player.runAnim[1], player.currentAnim)
		assert.Equal(t, true, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
		assert.EqualFloat(t, 49.901, player.Stamina)
	})

	t.Run("going_forward_on_different_ground_level", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)

		newPos := rl.NewVector3(1.0, 0, 0)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyForward)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(rl.NewVector2(1, 0)).Return(float32(0.5)).Times(1) // going up

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: newPos.X, Y: 0.5, Z: newPos.Z}, player.Pos)
		assert.Equal(t, player.runAnim[1], player.currentAnim)
		assert.Equal(t, true, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("going_backward", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)

		newPos := rl.NewVector3(-1.0, 0, 0)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyBackward)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: newPos.X, Y: newPos.Y, Z: newPos.Z}, player.Pos)
		assert.Equal(t, player.runAnim[1], player.currentAnim)
		assert.Equal(t, true, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("going_left", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)

		newPos := rl.NewVector3(0.0, 0, -1.0)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyLeft)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: newPos.X, Y: newPos.Y, Z: newPos.Z}, player.Pos)
		assert.Equal(t, player.runAnim[1], player.currentAnim)
		assert.Equal(t, true, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("going_right", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)

		newPos := rl.NewVector3(0.0, 0, 1.0)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyRight)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		game.setPlayer(player)

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: newPos.X, Y: newPos.Y, Z: newPos.Z}, player.Pos)
		assert.Equal(t, player.runAnim[1], player.currentAnim)
		assert.Equal(t, true, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("punch", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.punchAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyPunch)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		player.Update(dt)

		assert.Equal(t, player.punchAnim[1], player.currentAnim)
		assert.Equal(t, false, player.Running)
		assert.Equal(t, true, player.Punching)
		assert.Equal(t, false, player.Jumping)
		assert.EqualFloat(t, 99.604, player.Stamina)
	})

	t.Run("jump", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.jumpAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)

		inputStub.KeysPressed = append(inputStub.KeysPressed, KeyJump)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		player.Update(dt)

		assert.Equal(t, 1.0, player.Pos.Y)
		assert.Equal(t, player.jumpAnim[1], player.currentAnim)
		assert.Equal(t, false, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, true, player.Jumping)
		assert.EqualFloat(t, 99.802, player.Stamina)
	})

	t.Run("jump_loop", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}}}
		player.jumpAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'j', 'u', 'm', 'p'}}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)

		m.EXPECT().CheckCollision(player).Return(false).AnyTimes()
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		inputStub.KeysPressed = append(inputStub.KeysPressed, KeyJump)

		newPosY := pos.Y
		jumpDeltas := []float32{1, 0.75, 0.5, 0.25, 0, -0.25, -0.5, -0.75, -1}
		for i := range jumpDeltas {
			t.Logf("jump loop %d", i)

			animFrame := float32(i + 1)
			animPlaying := player.jumpAnim[1]
			if i == len(jumpDeltas)-1 { // TODO: for now, last update plays the idle animation instead of the jump one - we must fix that
				animFrame = 1
				animPlaying = player.idleAnim[1]
			}

			player.Update(dt)

			newPosY += jumpDeltas[i]

			assert.Equal(t, newPosY, player.Pos.Y)
			assert.Equal(t, animPlaying, player.currentAnim)
			assert.Equal(t, animFrame, float32(player.animCurrentFrame))
			assert.Equal(t, false, player.Running)
			assert.Equal(t, false, player.Punching)
			assert.Equal(t, i < len(jumpDeltas)-1, player.Jumping) // Last update should set Jumping to false
		}
		assert.EqualFloat(t, 98.916016, player.Stamina)
	})

	t.Run("jump_loop_forward_with_height_difference", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}}}
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'r', 'u', 'n'}}}
		player.jumpAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'j', 'u', 'm', 'p'}}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyForward)

		m.EXPECT().CheckCollision(player).Return(false).AnyTimes()

		inputStub.KeysPressed = append(inputStub.KeysPressed, KeyJump)

		newPos := rl.Vector3Add(pos, rl.Vector3{X: 1, Y: 0, Z: 0})
		newPosY := pos.Y
		jumpDeltas := []float32{1, 0.75, 0.5, 0.25, 0, -0.25, -0.5, -0.75, -0.5}
		for i := range jumpDeltas {
			t.Logf("jump loop %d", i)

			animFrame := float32(i + 1)
			animPlaying := player.jumpAnim[1]
			if i == len(jumpDeltas)-1 { // TODO: for now, last update plays the idle animation instead of the jump one - we must fix that
				animFrame = 1
				animPlaying = player.runAnim[1]
			}

			switch i {
			case 0:
				m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).Times(2) // beginning jump at height 0
			default:
				newPos = rl.Vector3Add(newPos, rl.Vector3{X: 1, Y: 0, Z: 0})     // going forward
				m.EXPECT().GetHeight(gomock.Any()).Return(float32(0.5)).Times(1) // terrain surelevated
			}

			player.Update(dt)

			newPosY += jumpDeltas[i]

			t.Log(newPosY, player.Pos.Y)
			assert.Equal(t, newPosY, player.Pos.Y)
			assert.Equal(t, animPlaying, player.currentAnim)
			assert.Equal(t, animFrame, float32(player.animCurrentFrame))
			assert.Equal(t, true, newPos.X > pos.X) // Assert that we're going forward
			assert.Equal(t, false, player.Punching)
			assert.Equal(t, true, player.Running)
			assert.Equal(t, i < len(jumpDeltas)-1, player.Jumping) // Last update should set Jumping to false
		}
		assert.EqualFloat(t, 98.31702, player.Stamina)
	})

	t.Run("collision_with_map_obstacles", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyForward)

		m.EXPECT().CheckCollision(player).Return(true).Times(1)

		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: pos.X, Y: pos.Y, Z: pos.Z}, player.Pos)
		assert.Equal(t, player.runAnim[1], player.currentAnim)
		assert.Equal(t, true, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("collision_with_a_monster", func(t *testing.T) {
		t.Run("collision", func(t *testing.T) {
			ctrl := gomock.NewController(t)

			pos := rl.NewVector3(0, 0, 0)
			player := NewPlayer(pos)
			player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

			cameraStub := NewCameraStub(pos)
			inputStub := &InputStub{}
			m := NewMockMap(ctrl)
			game := newTestGame(inputStub, cameraStub, m)
			game.setPlayer(player)

			monsterPos := rl.NewVector3(0, 0, 1.5) // just close enough to the right to collide with the player
			monster := NewMonster(monsterPos, 0)
			game.addMonster(monster)

			inputStub.KeysDown = append(inputStub.KeysDown, KeyRight)

			m.EXPECT().CheckCollision(player).Return(false).Times(1)
			m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

			player.Update(dt)

			assert.Equal(t, rl.Vector3{X: pos.X, Y: pos.Y, Z: pos.Z}, player.Pos)
			assert.Equal(t, player.runAnim[1], player.currentAnim)
			assert.Equal(t, true, player.Running)
			assert.Equal(t, false, player.Punching)
			assert.Equal(t, false, player.Jumping)
		})

		t.Run("no_collision", func(t *testing.T) {
			ctrl := gomock.NewController(t)

			pos := rl.NewVector3(0, 0, 0)
			player := NewPlayer(pos)
			player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

			cameraStub := NewCameraStub(pos)
			inputStub := &InputStub{}
			m := NewMockMap(ctrl)
			game := newTestGame(inputStub, cameraStub, m)
			game.setPlayer(player)

			monsterPos := rl.NewVector3(0, 0, 1.7) // too far to the right to collide with the player
			monster := NewMonster(monsterPos, 0)
			game.addMonster(monster)

			newPos := rl.NewVector3(0.0, 0, 1.0)

			inputStub.KeysDown = append(inputStub.KeysDown, KeyRight)

			m.EXPECT().CheckCollision(player).Return(false).Times(1)
			m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

			game.setPlayer(player)

			player.Update(dt)

			assert.Equal(t, rl.Vector3{X: newPos.X, Y: newPos.Y, Z: newPos.Z}, player.Pos)
			assert.Equal(t, player.runAnim[1], player.currentAnim)
			assert.Equal(t, true, player.Running)
			assert.Equal(t, false, player.Punching)
			assert.Equal(t, false, player.Jumping)
		})
	})

	t.Run("grab_loop", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}}}
		player.grabAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'g', 'r', 'a', 'b'}}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)

		m.EXPECT().CheckCollision(player).Return(false).AnyTimes()
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		inputStub.KeysPressed = append(inputStub.KeysPressed, KeyGrab)

		apple := NewApple(rl.NewVector3(0.1, 0, 0)) // right in front of the user
		game.Consumables.AddConsumable(apple)

		for i := range player.grabAnim[1].KeyframeCount {
			t.Logf("jump loop %d", i)

			animFrame := float32(i + 1)
			animPlaying := player.grabAnim[1]
			if i == player.grabAnim[1].KeyframeCount-1 { // TODO: for now, last update plays the idle animation instead of the grab one - we must fix that
				animFrame = 1
				animPlaying = player.idleAnim[1]
			}

			player.Update(dt)

			assert.Equal(t, animPlaying, player.currentAnim)
			assert.Equal(t, animFrame, float32(player.animCurrentFrame))
		}
		assert.EqualFloat(t, 100, player.Stamina) // grabbing does not consume any stamina
		assert.Equal(t, 1, len(player.Bag.Consumables))
	})

	t.Run("try_to_grab_but_inventory_is_full", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)
		player.Bag.Capacity = 0 // No room for anything in the bag. Pretty useless bag

		m.EXPECT().CheckCollision(player).Return(false).AnyTimes()
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		inputStub.KeysPressed = append(inputStub.KeysPressed, KeyGrab)

		apple := NewApple(rl.NewVector3(0.1, 0, 0)) // right in front of the user
		game.Consumables.AddConsumable(apple)

		player.Update(dt)

		assert.EqualFloat(t, 100, player.Stamina) // grabbing does not consume any stamina
		assert.Equal(t, 0, len(player.Bag.Consumables))
		assert.Equal(t, player.idleAnim[1], player.currentAnim)
	})

	t.Run("try_to_grab_but_apple_is_too_far_away", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)

		m.EXPECT().CheckCollision(player).Return(false).AnyTimes()
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		inputStub.KeysPressed = append(inputStub.KeysPressed, KeyGrab)

		apple := NewApple(rl.NewVector3(1, 0, 0)) // far in front of the user
		game.Consumables.AddConsumable(apple)

		player.Update(dt)

		assert.EqualFloat(t, 100, player.Stamina) // grabbing does not consume any stamina
		assert.Equal(t, 0, len(player.Bag.Consumables))
		assert.Equal(t, player.idleAnim[1], player.currentAnim)
	})

	t.Run("consume", func(t *testing.T) {
		t.Run("first_apple_in_inventory", func(t *testing.T) {
			ctrl := gomock.NewController(t)

			pos := rl.NewVector3(0, 0, 0)
			player := NewPlayer(pos)
			player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}}}

			cameraStub := NewCameraStub(pos)
			inputStub := &InputStub{}
			m := NewMockMap(ctrl)
			game := newTestGame(inputStub, cameraStub, m)
			game.setPlayer(player)

			player.Health = 50 // player in bad shape

			for range player.Bag.Capacity {
				apple := NewApple(pos)
				player.Bag.AddConsumable(apple)
			}

			m.EXPECT().CheckCollision(player).Return(false).AnyTimes()
			m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

			inputStub.KeysPressed = append(inputStub.KeysPressed, KeyInventoryConsume)

			apple := NewApple(rl.NewVector3(1, 0, 0)) // far in front of the user
			game.Consumables.AddConsumable(apple)

			player.Update(dt)

			assert.EqualFloat(t, 100, player.Stamina) // consuming an apple does not consume any stamina
			assert.EqualFloat(t, 70, player.Health)   // consuming an apple regenerates player's health
			assert.Equal(t, 9, len(player.Bag.Consumables))
			assert.Equal(t, player.idleAnim[1], player.currentAnim) // No animation for consuming, playing idle
		})
		t.Run("select_second_apple_in_inventory_and_consume_it", func(t *testing.T) {
			ctrl := gomock.NewController(t)

			pos := rl.NewVector3(0, 0, 0)
			player := NewPlayer(pos)
			player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}}}

			cameraStub := NewCameraStub(pos)
			inputStub := &InputStub{}
			m := NewMockMap(ctrl)
			game := newTestGame(inputStub, cameraStub, m)
			game.setPlayer(player)

			player.Health = 50 // player in bad shape

			for range player.Bag.Capacity {
				apple := NewApple(pos)
				player.Bag.AddConsumable(apple)
			}

			m.EXPECT().CheckCollision(player).Return(false).AnyTimes()
			m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

			inputStub.KeysPressed = append(inputStub.KeysPressed, KeyInventoryRight)
			inputStub.KeysPressed = append(inputStub.KeysPressed, KeyInventoryConsume)

			apple := NewApple(rl.NewVector3(1, 0, 0)) // far in front of the user
			game.Consumables.AddConsumable(apple)

			player.Update(dt)

			assert.EqualFloat(t, 100, player.Stamina) // consuming an apple does not consume any stamina
			assert.EqualFloat(t, 70, player.Health)   // consuming an apple regenerates player's health
			assert.Equal(t, 9, len(player.Bag.Consumables))
			assert.Equal(t, player.idleAnim[1], player.currentAnim) // No animation for consuming, playing idle
		})
	})

	t.Run("takes_damages_and_dies", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		player.deathAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraStub := NewCameraStub(pos)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraStub, m)
		game.setPlayer(player)

		monsterPos := rl.NewVector3(0, 1.2, 1.6)
		monster := NewMonster(monsterPos, 0)
		game.addMonster(monster)

		// The player takes the damage before it updates
		player.TakesDamage(dt, 100)
		assert.EqualFloat(t, 0, player.Health)
		assert.Equal(t, true, player.Dead)
		assert.Equal(t, 0, player.animCurrentFrame)

		player.Update(dt)

		assert.Equal(t, player.deathAnim[1], player.currentAnim) // Then, at player update, only the death animation should play
		assert.EqualFloat(t, 0, player.Health)
		assert.Equal(t, true, player.Dead)
	})
}
