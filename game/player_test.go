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

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()

		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.idleAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, player.Running, false)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("going_forward", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()
		cameraMock.EXPECT().MoveForward(float32(1), uint8(1)).Times(1)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyForward)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.runAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, player.Running, true)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("going_backward", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()
		cameraMock.EXPECT().MoveForward(float32(-1), uint8(1)).Times(1)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyBackward)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.runAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, player.Running, true)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("going_left", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()
		cameraMock.EXPECT().MoveRight(float32(-1), uint8(1)).Times(1)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyLeft)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.runAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, player.Running, true)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("going_right", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()
		cameraMock.EXPECT().MoveRight(float32(1), uint8(1)).Times(1)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyRight)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.runAnim[1], float32(1)).Times(1)

		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.Running, true)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("punch", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.punchAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()

		inputStub.KeysDown = append(inputStub.KeysDown, KeyPunch)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.punchAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, player.Running, false)
		assert.Equal(t, player.Punching, true)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("jump", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.jumpAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.SetPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()
		cameraMock.EXPECT().MoveUp(float32(1)).Times(1)

		inputStub.KeysPressed = append(inputStub.KeysPressed, KeyJump)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.jumpAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, player.Running, false)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, true)
	})

	// TODO: check collisions:
	//	- with ground
	//	- with monsters
}
