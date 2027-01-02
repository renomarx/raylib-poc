# raylib-poc

## Install & run

- Eventually follow the requirements for raylib-go: https://github.com/gen2brain/raylib-go

- Install go: https://go.dev/doc/install

- Run:

```bash
go run .
```

## Play

- Use ZQSD to move (AZERTY keyboard)

- Use mouse to move the camera

- Press Esc to escape the game

- Press "R" to punch

- Press "E" to grab consumables

- Press Left and Right no navigate the inventory, and "C" to consume

## Dev

- Generate mocks:

  ```bash
  # if not already installed
  go install github.com/golang/mock/mockgen@latest

  # (re-)generate all mocks
  go generate ./...
  ```

- Test:

  ```bash
  go test ./...
  ```

### Cheatsheet

- Inspect a glb file using [f3d](https://f3d.app/):

  ```bash
  f3d art/characters/animations/run.glb --animation-index=1 --verbose
  ```

- Render a model to an image using [f3d](https://f3d.app/):

  ```bash
  f3d art/consumables/EverythingLibrary_Consumables_002_apple.glb --resolution 600,600 --no-background --output=art/consumables/apple_pic.png
  ```

## TODO

- [x] Custom camera
- [x] Jump
- [x] Refacto:
  - [x] Separate objects in files
  - [x] Separate game and graphics package
  - [x] Load assets outside game logic (for assets to be re-usable)
  - [x] Make interfaces for inputs and camera to be able to unit test
  - [x] Unit tests
- [x] Monster punch
- [x] Player die & restart
- [x] User interface
- [x] Terrain procedural generation
- [x] Refacto: simplify player & camera movements
- [x] Add directionnal light
- [x] Trees & co, with collisions
- [x] Inventory & grabbing consumables
- [X] Add unit tests: cover all player actions with unit tests
- [x] Multiple monsters with random aparitions
- [x] Character progression
- [ ] Save & load
- [ ] Azerty keyboard and joystick handling
