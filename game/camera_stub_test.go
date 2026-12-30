package game

import rl "github.com/gen2brain/raylib-go/raylib"

type CameraStub RawCamera

func NewCameraStub(target rl.Vector3) *RawCamera {
	camera := rl.Camera{}
	camera.Up = rl.NewVector3(0.0, 1.0, 0.0)
	camera.Fovy = 75.0
	camera.Projection = rl.CameraPerspective

	camera.Target = target
	camera.Position = target.Add(rl.Vector3{X: -1, Y: 1.2, Z: 0}) // right behind the target

	return &RawCamera{Camera: &camera}
}
