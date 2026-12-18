package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game"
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

	// MAP
	imMap := rl.LoadImage("art/terrain/cubicmap.png") // Load cubicmap image (RAM)
	cubicmap := rl.LoadTextureFromImage(imMap)        // Convert image to texture to display (VRAM)
	mesh := rl.GenMeshCubicmap(*imMap, rl.NewVector3(1.0, 3.0, 1.0))
	model := rl.LoadModelFromMesh(mesh)

	// NOTE: By default each cube is mapped to one part of texture atlas
	texture := rl.LoadTexture("art/terrain/cubicmap_atlas.png") // load map texture
	model.Materials.GetMap(rl.MapDiffuse).Texture = texture     // Set map diffuse texture
	// Get map image data to be used for collision detectio
	mapPixels := rl.LoadImageColors(imMap)
	rl.UnloadImage(imMap) // Unload image from RAM

	mapPosition := rl.NewVector3(-16.0, 0.0, -8.0) // Set model position

	// GAME
	g := game.NewGame(&camera)
	g.Map = &game.Map{
		Cubicmap: cubicmap,
		Position: mapPosition,
		Pixels:   mapPixels,
	}

	// PLAYER
	player := game.NewPlayer(camera.Target)
	player.Load()
	g.Player = player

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
		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)
		rl.BeginMode3D(camera)
		rl.DrawModel(model, mapPosition, 1.0, rl.White) // Draw maze map

		player.Draw(g, dt)
		monster.Draw(g, dt)

		rl.EndMode3D()
		rl.DrawTextureEx(cubicmap, rl.NewVector2(float32(rl.GetScreenWidth())-float32(cubicmap.Width)*4.0-20, 20.0), 0.0, 4.0, rl.White)
		rl.DrawRectangleLines(int32(rl.GetScreenWidth())-cubicmap.Width*4-20, 20, cubicmap.Width*4, cubicmap.Height*4, rl.Green)
		// Draw player position radar
		rl.DrawRectangle(int32(rl.GetScreenWidth()-int(cubicmap.Width*4)-20+(player.CellX*4)), int32(20+player.CellY*4), 4, 4, rl.Red)

		rl.DrawFPS(10, 10)

		rl.EndDrawing()
		//----------------------------------------------------------------------------------
	}

	// De-Initialization
	//--------------------------------------------------------------------------------------
	rl.UnloadTexture(cubicmap) // Unload cubicmap texture
	rl.UnloadTexture(texture)  // Unload map texture
	rl.UnloadModel(model)      // Unload map model
	monster.Unload(g)
	player.Unload(g)
	rl.CloseWindow() // Close window and OpenGL context
	//--------------------------------------------------------------------------------------
}
