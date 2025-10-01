package main

import (
	"fmt"
	"math"
	"syscall/js"
	"time"
)

// --- Game State Enum ---
type GameState int

const (
	StatePlaying GameState = iota
	StateGameOver
)

// --- Constants and Structs ---
const (
	TileSize     = 32
	MapWidth     = 20
	MapHeight    = 15
	TileGrass    = 0
	TilePath     = 1
	TowerCost    = 25
	EnemyBounty  = 5
	InitialMoney = 100
	InitialLives = 5
)

type Vec2D struct{ X, Y float64 }
type GameMap struct {
	Width, Height int
	Data          [][]int
}
type Sprite struct {
	Width, Height int
	Data          []byte
}
type Player struct{ Money, Lives int }
type Enemy struct {
	Sprite          *Sprite
	Position        Vec2D
	Path            []Vec2D
	CurrentWaypoint int
	Speed           float64
	Health          int
}
type Tower struct {
	Position     Vec2D
	Range        float64
	FireRate     float64
	FireCooldown float64
	Target       *Enemy
	Damage       int
}

// --- Global Variables ---
var (
	window      js.Value
	document    js.Value
	canvas      js.Value
	ctx         js.Value
	gameMap     *GameMap
	enemies     []*Enemy
	towers      []*Tower
	player      *Player
	lastFrame   time.Time
	enemySprite *Sprite
	gamePath    []Vec2D
	gameState   GameState
)

// --- Initialization ---

func NewGameMap() *GameMap {
	data := make([][]int, MapHeight)
	for i := range data {
		data[i] = make([]int, MapWidth)
	}
	for i := 0; i < 8; i++ {
		data[7][i] = TilePath
	}
	for i := 3; i < 8; i++ {
		data[i][7] = TilePath
	}
	for i := 7; i < 15; i++ {
		data[3][i] = TilePath
	}
	for i := 3; i < 11; i++ {
		data[i][14] = TilePath
	}
	for i := 14; i < 20; i++ {
		data[10][i] = TilePath
	}
	return &GameMap{Width: MapWidth, Height: MapHeight, Data: data}
}

func createPathFromMap(gmap *GameMap) []Vec2D {
	var path []Vec2D
	path = append(path, Vec2D{X: -16, Y: 7.5 * TileSize})
	path = append(path, Vec2D{X: 7.5 * TileSize, Y: 7.5 * TileSize})
	path = append(path, Vec2D{X: 7.5 * TileSize, Y: 3.5 * TileSize})
	path = append(path, Vec2D{X: 14.5 * TileSize, Y: 3.5 * TileSize})
	path = append(path, Vec2D{X: 14.5 * TileSize, Y: 10.5 * TileSize})
	path = append(path, Vec2D{X: 20.5 * TileSize, Y: 10.5 * TileSize})
	return path
}

func NewEnemySprite() *Sprite {
	width, height := 16, 16
	data := make([]byte, width*height*4)
	yellow := []byte{255, 255, 0, 255}
	black := []byte{0, 0, 0, 255}
	for y := 3; y < 15; y++ {
		for x := 4; x < 12; x++ {
			setPixel(data, width, x, y, yellow)
		}
	}
	setPixel(data, width, 6, 6, black)
	setPixel(data, width, 9, 6, black)
	setPixel(data, width, 6, 10, black)
	setPixel(data, width, 7, 11, black)
	setPixel(data, width, 8, 11, black)
	setPixel(data, width, 9, 10, black)
	return &Sprite{Width: width, Height: height, Data: data}
}

// --- Game Setup ---

func setupGame() {
	player = &Player{Money: InitialMoney, Lives: InitialLives}
	towers = make([]*Tower, 0)
	enemies = make([]*Enemy, 0)
	gameState = StatePlaying
	spawnEnemy()
}

// --- Event Handling ---

func mouseClickHandler(this js.Value, args []js.Value) interface{} {
	if gameState == StateGameOver {
		fmt.Println("Restarting game...")
		setupGame() // Restart the game
		return nil
	}

	// --- Tower placement logic ---
	if player.Money < TowerCost {
		fmt.Println("Not enough money to build a tower!")
		return nil
	}
	mouseX := args[0].Get("offsetX").Float()
	mouseY := args[0].Get("offsetY").Float()
	tileX, tileY := int(mouseX/TileSize), int(mouseY/TileSize)

	if tileX >= 0 && tileX < MapWidth && tileY >= 0 && tileY < MapHeight {
		if gameMap.Data[tileY][tileX] == TileGrass {
			// Check if a tower already exists here
			isOccupied := false
			for _, t := range towers {
				if int(t.Position.X/TileSize) == tileX && int(t.Position.Y/TileSize) == tileY {
					isOccupied = true
					break
				}
			}
			if !isOccupied {
				player.Money -= TowerCost
				newTower := &Tower{
					Position:     Vec2D{X: (float64(tileX) + 0.5) * TileSize, Y: (float64(tileY) + 0.5) * TileSize},
					Range:        100.0,
					FireRate:     0.5,
					FireCooldown: 0.0,
					Damage:       10,
				}
				towers = append(towers, newTower)
			}
		}
	}
	return nil
}

// --- Game Logic ---

func spawnEnemy() {
	newEnemy := &Enemy{
		Sprite:          enemySprite,
		Path:            gamePath,
		CurrentWaypoint: 1,
		Speed:           1.5,
		Health:          100,
	}
	newEnemy.Position = gamePath[0]
	enemies = append(enemies, newEnemy)
}

// --- Main Game Loop ---

func main() {
	fmt.Println("Go WebAssembly Game Initializing...")
	window, document = js.Global(), js.Global().Get("document")
	canvas = document.Call("getElementById", "gameCanvas")
	ctx = canvas.Call("getContext", "2d")
	canvas.Set("width", MapWidth*TileSize)
	canvas.Set("height", MapHeight*TileSize)

	canvas.Call("addEventListener", "mousedown", js.FuncOf(mouseClickHandler))

	gameMap = NewGameMap()
	gamePath = createPathFromMap(gameMap)
	enemySprite = NewEnemySprite()
	lastFrame = time.Now()

	setupGame() // Initial game setup

	var renderFrame js.Func
	renderFrame = js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		now := time.Now()
		dt := now.Sub(lastFrame).Seconds()
		lastFrame = now
		update(dt)
		render()
		window.Call("requestAnimationFrame", renderFrame)
		return nil
	})
	defer renderFrame.Release()
	window.Call("requestAnimationFrame", renderFrame)
	<-make(chan bool)
}

func update(dt float64) {
	if gameState != StatePlaying {
		return // Stop all game logic if not playing
	}

	if len(enemies) == 0 {
		spawnEnemy()
	}

	survivingEnemies := make([]*Enemy, 0, len(enemies))
	for _, enemy := range enemies {
		if enemy.Health <= 0 {
			player.Money += EnemyBounty
			continue
		}
		if enemy.CurrentWaypoint >= len(enemy.Path) {
			player.Lives--
			if player.Lives <= 0 {
				player.Lives = 0
				gameState = StateGameOver
				fmt.Println("Game Over!")
			}
			continue
		}
		target := enemy.Path[enemy.CurrentWaypoint]
		dx, dy := target.X-enemy.Position.X, target.Y-enemy.Position.Y
		distance := math.Sqrt(dx*dx + dy*dy)
		moveDist := enemy.Speed * TileSize * dt
		if distance < moveDist {
			enemy.Position = target
			enemy.CurrentWaypoint++
		} else {
			enemy.Position.X += (dx / distance) * moveDist
			enemy.Position.Y += (dy / distance) * moveDist
		}
		survivingEnemies = append(survivingEnemies, enemy)
	}
	enemies = survivingEnemies

	for _, tower := range towers {
		if tower.FireCooldown > 0 {
			tower.FireCooldown -= dt
		}
		if tower.Target != nil {
			dx, dy := tower.Target.Position.X-tower.Position.X, tower.Target.Position.Y-tower.Position.Y
			if math.Sqrt(dx*dx+dy*dy) > tower.Range || tower.Target.Health <= 0 {
				tower.Target = nil
			}
		}
		if tower.Target == nil {
			for _, enemy := range enemies {
				dx, dy := enemy.Position.X-tower.Position.X, enemy.Position.Y-tower.Position.Y
				if math.Sqrt(dx*dx+dy*dy) <= tower.Range {
					tower.Target = enemy
					break
				}
			}
		}
		if tower.Target != nil && tower.FireCooldown <= 0 {
			tower.Target.Health -= tower.Damage
			tower.FireCooldown = tower.FireRate
		}
	}
}

func render() {
	ctx.Set("fillStyle", "#333")
	ctx.Call("fillRect", 0, 0, MapWidth*TileSize, MapHeight*TileSize)
	renderMap()

	for _, enemy := range enemies {
		drawX := enemy.Position.X - float64(enemy.Sprite.Width)/2
		drawY := enemy.Position.Y - float64(enemy.Sprite.Height)/2
		renderSprite(enemy.Sprite, drawX, drawY)
		healthPercentage := float64(enemy.Health) / 100.0
		ctx.Set("fillStyle", "red")
		ctx.Call("fillRect", drawX, drawY-5, float64(enemy.Sprite.Width), 4)
		ctx.Set("fillStyle", "green")
		ctx.Call("fillRect", drawX, drawY-5, float64(enemy.Sprite.Width)*healthPercentage, 4)
	}

	for _, tower := range towers {
		ctx.Set("fillStyle", "#4a4e69")
		ctx.Call("beginPath")
		ctx.Call("arc", tower.Position.X, tower.Position.Y, TileSize/2-4, 0, 2*math.Pi)
		ctx.Call("fill")
		ctx.Set("fillStyle", "#9a8c98")
		ctx.Call("beginPath")
		ctx.Call("arc", tower.Position.X, tower.Position.Y, TileSize/4, 0, 2*math.Pi)
		ctx.Call("fill")
		if tower.Target != nil && tower.FireCooldown > tower.FireRate-0.1 {
			ctx.Set("strokeStyle", "#ff0000")
			ctx.Set("lineWidth", 2)
			ctx.Call("beginPath")
			ctx.Call("moveTo", tower.Position.X, tower.Position.Y)
			ctx.Call("lineTo", tower.Target.Position.X, tower.Target.Position.Y)
			ctx.Call("stroke")
		}
	}

	renderUI()

	if gameState == StateGameOver {
		// Draw Game Over screen
		ctx.Set("fillStyle", "rgba(0, 0, 0, 0.7)")
		ctx.Call("fillRect", 0, 0, MapWidth*TileSize, MapHeight*TileSize)
		ctx.Set("fillStyle", "white")
		ctx.Set("font", "60px Arial")
		ctx.Set("textAlign", "center")
		ctx.Call("fillText", "Game Over", (MapWidth*TileSize)/2, (MapHeight*TileSize)/2)
		ctx.Set("font", "24px Arial")
		ctx.Call("fillText", "Click to Restart", (MapWidth*TileSize)/2, (MapHeight*TileSize)/2+40)
	}
}

func renderUI() {
	ctx.Set("fillStyle", "white")
	ctx.Set("font", "24px Arial")
	ctx.Set("textAlign", "left")
	ctx.Call("fillText", fmt.Sprintf("Money: %d", player.Money), 10, 30)
	ctx.Call("fillText", fmt.Sprintf("Lives: %d", player.Lives), 10, 60)
}

// --- Rendering Helpers ---
func renderMap() {
	for y := 0; y < gameMap.Height; y++ {
		for x := 0; x < gameMap.Width; x++ {
			switch gameMap.Data[y][x] {
			case TileGrass:
				ctx.Set("fillStyle", "#2a9d8f")
			case TilePath:
				ctx.Set("fillStyle", "#e9c46a")
			}
			ctx.Call("fillRect", x*TileSize, y*TileSize, TileSize, TileSize)
		}
	}
}
func renderSprite(sprite *Sprite, x, y float64) {
	jsData := js.Global().Get("Uint8Array").New(len(sprite.Data))
	js.CopyBytesToJS(jsData, sprite.Data)
	clampedData := js.Global().Get("Uint8ClampedArray").New(jsData)
	imageData := js.Global().Get("ImageData").New(clampedData, sprite.Width, sprite.Height)
	ctx.Call("putImageData", imageData, x, y)
}
func setPixel(data []byte, pitch, x, y int, color []byte) {
	offset := (y*pitch + x) * 4
	if offset+3 < len(data) {
		data[offset] = color[0]
		data[offset+1] = color[1]
		data[offset+2] = color[2]
		data[offset+3] = color[3]
	}
}
