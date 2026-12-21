//go:generate mockgen -source=./animations.go -destination=./animations_mock_test.go -package=game
package game

import rl "github.com/gen2brain/raylib-go/raylib"

type Animator interface {
	UpdateModelAnimation(model rl.Model, anim rl.ModelAnimation, frame float32)
}

type RawAnimator struct{}

func (a *RawAnimator) UpdateModelAnimation(model rl.Model, anim rl.ModelAnimation, frame float32) {
	rl.UpdateModelAnimation(model, anim, frame)
}
