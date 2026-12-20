package game

import rl "github.com/gen2brain/raylib-go/raylib"

type InputMock struct {
	KeysDown       []Key
	KeysPressed    []Key
	MouseDelta     rl.Vector2
	MouseWheelMove float32
}

func (input *InputMock) IsKeyDown(key Key) bool {
	for _, k := range input.KeysDown {
		if k == key {
			return true
		}
	}
	return false
}

func (input *InputMock) IsKeyPressed(key Key) bool {
	for _, k := range input.KeysPressed {
		if k == key {
			return true
		}
	}
	return false
}

func (input *InputMock) GetMouseDelta() rl.Vector2 {
	return input.MouseDelta
}

func (input *InputMock) GetMouseWheelMove() float32 {
	return input.MouseWheelMove
}
