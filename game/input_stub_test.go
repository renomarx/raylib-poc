package game

import rl "github.com/gen2brain/raylib-go/raylib"

type InputStub struct {
	KeysDown       []Key
	KeysPressed    []Key
	MouseDelta     rl.Vector2
	MouseWheelMove float32
}

func (input *InputStub) IsKeyDown(key Key) bool {
	for _, k := range input.KeysDown {
		if k == key {
			return true
		}
	}
	return false
}

func (input *InputStub) IsKeyPressed(key Key) bool {
	for _, k := range input.KeysPressed {
		if k == key {
			return true
		}
	}
	return false
}

func (input *InputStub) GetMouseDelta() rl.Vector2 {
	return input.MouseDelta
}

func (input *InputStub) GetMouseWheelMove() float32 {
	return input.MouseWheelMove
}
