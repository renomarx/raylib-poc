package game

import rl "github.com/gen2brain/raylib-go/raylib"

type Key int32

const (
	KeyForward Key = rl.KeyA
	KeyBackward
	KeyLeft
	KeyRight
	KeyPunch
	KeyJump
)

type Input interface {
	IsKeyDown(key Key) bool
	IsKeyPressed(key Key) bool
	GetMouseDelta() rl.Vector2
	GetMouseWheelMove() float32
}

type RawInput struct{}

func (ri RawInput) IsKeyDown(key Key) bool {
	return rl.IsKeyDown(int32(key))
}

func (ri RawInput) IsKeyPressed(key Key) bool {
	return rl.IsKeyPressed(int32(key))
}

func (ri RawInput) GetMouseDelta() rl.Vector2 {
	return rl.GetMouseDelta()
}

func (ri RawInput) GetMouseWheelMove() float32 {
	return rl.GetMouseWheelMove()
}
