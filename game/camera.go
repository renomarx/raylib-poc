//go:generate mockgen -source=./camera.go -destination=./camera_mock_test.go -package=game
package game

import rl "github.com/gen2brain/raylib-go/raylib"

type Camera interface {
	MoveForward(distance float32, moveInWorldPlane uint8)
	MoveRight(distance float32, moveInWorldPlane uint8)
	MoveToTarget(delta float32)
	MoveUp(distance float32)
	Yaw(angle float32, rotateAroundTarget uint8)
	Pitch(angle float32, lockView uint8, rotateAroundTarget uint8, rotateUp uint8)

	GetPosition() rl.Vector3
	SetPosition(rl.Vector3)
	GetTarget() rl.Vector3
	SetTarget(rl.Vector3)
}

type RawCamera struct {
	*rl.Camera
}

func (camera RawCamera) MoveForward(distance float32, moveInWorldPlane uint8) {
	rl.CameraMoveForward(camera.Camera, distance, moveInWorldPlane)
}

func (camera RawCamera) MoveRight(distance float32, moveInWorldPlane uint8) {
	rl.CameraMoveRight(camera.Camera, distance, moveInWorldPlane)
}

func (camera RawCamera) MoveToTarget(delta float32) {
	rl.CameraMoveToTarget(camera.Camera, delta)
}

func (camera RawCamera) MoveUp(distance float32) {
	rl.CameraMoveUp(camera.Camera, distance)
}

func (camera RawCamera) Yaw(angle float32, rotateAroundTarget uint8) {
	rl.CameraYaw(camera.Camera, angle, rotateAroundTarget)
}

func (camera RawCamera) Pitch(angle float32, lockView uint8, rotateAroundTarget uint8, rotateUp uint8) {
	rl.CameraPitch(camera.Camera, angle, lockView, rotateAroundTarget, rotateUp)
}

func (camera RawCamera) GetPosition() rl.Vector3 {
	return camera.Position
}

func (camera RawCamera) SetPosition(pos rl.Vector3) {
	camera.Position = pos
}

func (camera RawCamera) GetTarget() rl.Vector3 {
	return camera.Target
}

func (camera RawCamera) SetTarget(target rl.Vector3) {
	camera.Target = target
}

func isPointTargeted(camera Camera, pos rl.Vector3) bool {
	camPos := rl.Vector2{X: camera.GetPosition().X, Y: camera.GetPosition().Z}
	camTarget := rl.Vector2{X: camera.GetTarget().X, Y: camera.GetTarget().Z}
	pos2d := rl.Vector2{X: pos.X, Y: pos.Z}

	// Calculate angle between two vectors, considering a common origin (camTarget)
	v1Normal := rl.Vector2Normalize(rl.Vector2Subtract(camPos, camTarget))
	v2Normal := rl.Vector2Normalize(rl.Vector2Subtract(pos2d, camTarget))
	angle := rl.Vector2Angle(v1Normal, v2Normal) * rl.Rad2deg

	return angle+30 >= 180 || angle-30 <= -180 // Aligned +- 30°
}
