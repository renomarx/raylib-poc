package game

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	gomock "github.com/golang/mock/gomock"
	"github.com/renomarx/raylib-poc/lib/assert"
)

func newTestGame(input Input, cam Camera, m Map) *Game {
	game := NewGame(nil)
	game.Input = input
	game.Camera = cam
	game.SetMap(m)

	return game
}

func TestPlayerUpdate(t *testing.T) {

	dt := float32(0.1)

	t.Run("idle", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()

		inputStub := &InputStub{}

		m := NewMockMap(ctrl)
		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test which anim is playing
		assert.Equal(t, player.Running, false)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("going_forward", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.Vector3{}
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()
		cameraMock.EXPECT().MoveForward(float32(1), uint8(1)).Times(1)

		inputStub := &InputStub{}
		inputStub.KeysDown = append(inputStub.KeysDown, KeyForward)

		m := NewMockMap(ctrl)
		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test modelAnimation updates
		assert.Equal(t, player.Running, true)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("going_backward", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.Vector3{}
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()
		cameraMock.EXPECT().MoveForward(float32(-1), uint8(1)).Times(1)

		inputStub := &InputStub{}
		inputStub.KeysDown = append(inputStub.KeysDown, KeyBackward)

		m := NewMockMap(ctrl)
		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test modelAnimation updates
		assert.Equal(t, player.Running, true)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("going_left", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.Vector3{}
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()
		cameraMock.EXPECT().MoveRight(float32(-1), uint8(1)).Times(1)

		inputStub := &InputStub{}
		inputStub.KeysDown = append(inputStub.KeysDown, KeyLeft)

		m := NewMockMap(ctrl)
		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test modelAnimation updates
		assert.Equal(t, player.Running, true)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("going_right", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.Vector3{}
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()
		cameraMock.EXPECT().MoveRight(float32(1), uint8(1)).Times(1)

		inputStub := &InputStub{}
		inputStub.KeysDown = append(inputStub.KeysDown, KeyRight)

		m := NewMockMap(ctrl)
		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test modelAnimation updates
		assert.Equal(t, player.Running, true)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("punch", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.Vector3{}
		player := NewPlayer(pos)
		player.punchAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()

		inputStub := &InputStub{}
		inputStub.KeysDown = append(inputStub.KeysDown, KeyPunch)

		m := NewMockMap(ctrl)
		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test modelAnimation updates
		assert.Equal(t, player.Running, false)
		assert.Equal(t, player.Punching, true)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("jump", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		pos := rl.Vector3{}
		player := NewPlayer(pos)
		player.jumpAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()
		cameraMock.EXPECT().MoveUp(float32(1)).Times(1)

		inputStub := &InputStub{}
		inputStub.KeysPressed = append(inputStub.KeysPressed, KeyJump)

		m := NewMockMap(ctrl)
		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test modelAnimation updates
		assert.Equal(t, player.Running, false)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, true)
		// TODO: test camera updates
	})

	// TODO: check collisions:
	//	- with ground
	//	- with monsters
}
