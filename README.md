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

- Use directional arrows or mouse to move the camera

- Press Esc to escape the game

- Press "R" to punch

## Cheatsheet

- Inspect a glb file using [f3d](https://f3d.app/):

  ```bash
  f3d art/characters/animations/run.glb --animation-index=1 --verbose
  ```

## TODO

- [X] Custom camera
- [ ] Refacto
- [ ] Jump
- [ ] Monster punch
- [ ] Player die & restart
- [ ] User interface
- [ ] Terrain procedural generation
- [ ] Collisions framework
- [ ] Inventory & grabbing consumables
- [ ] Multiple monsters with random aparitions
- [ ] Character progression
- [ ] Save & load
- [ ] Azerty keyboard and joystick handling
