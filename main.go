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
	camera := &rl.Camera{}

	// GAME
	g := game.NewGame()
	g.Load(camera)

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
	g.Unload()

	rl.CloseWindow() // Close window and OpenGL context
	//--------------------------------------------------------------------------------------
}
