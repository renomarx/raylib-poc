package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game"
	"github.com/renomarx/raylib-poc/graphics"
)

func main() {
	// Initialization
	//--------------------------------------------------------------------------------------
	var screenWidth int32 = 800
	var screenHeight int32 = 450

	// GLOBALS
	rl.InitWindow(screenWidth, screenHeight, "Killing dancing robots")
	rl.SetTargetFPS(60) // Set our game to run at 60 frames-per-second
	rl.DisableCursor()  // Locking the cursor to enable camera control with mouse

	// Define the camera to look into our 3d world
	camera := rl.Camera{}
	camera.Position = rl.NewVector3(0, 1.2, 0)
	camera.Target = rl.NewVector3(-0.8, 0.5, -0.8)
	camera.Up = rl.NewVector3(0.0, 1.0, 0.0)
	camera.Fovy = 75.0
	camera.Projection = rl.CameraPerspective

	// GAME
	g := game.NewGame(&camera)
	m := game.NewBasicMap()
	m.Load()
	g.SetMap(m)

	// PLAYER
	player := game.NewPlayer(camera.Target)
	player.Load()
	g.SetPlayer(player)

	// MONSTER
	monster := game.NewMonster(rl.NewVector3(-14, 0, -6), float32(rl.Deg2rad*90))
	monster.Load()
	g.AddMonster(monster)

	//--------------------------------------------------------------------------------------

	// Main game loop
	for !rl.WindowShouldClose() { // Detect window close button or ESC key
		dt := rl.GetFrameTime()

		// Update
		//----------------------------------------------------------------------------------

		g.Update(dt)

		// Custom camera mode; the ThirdPerson is good for a poc,
		// but lacks customization (invert Y-axis as example)
		// rl.UpdateCamera(&camera, rl.CameraThirdPerson)

		//----------------------------------------------------------------------------------
		// Draw
		//----------------------------------------------------------------------------------

		graphics.Draw(g, camera)

		//----------------------------------------------------------------------------------
	}

	// De-Initialization
	//--------------------------------------------------------------------------------------

	m.Unload()
	monster.Unload()
	player.Unload()

	rl.CloseWindow() // Close window and OpenGL context
	//--------------------------------------------------------------------------------------
}
