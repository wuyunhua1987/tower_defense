package main

import (
	"fmt"
	"math"
	"syscall/js"
)

// --- World Building (functions are unchanged) ---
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

// --- Rendering ---

func (g *Game) Render() {
	g.ctx.Set("fillStyle", "#333")
	g.ctx.Call("fillRect", 0, 0, MapWidth*TileSize, MapHeight*TileSize)
	g.renderMap()

	for _, enemy := range g.enemies {
		drawX := enemy.Position.X - float64(enemy.Sprite.Width)/2
		drawY := enemy.Position.Y - float64(enemy.Sprite.Height)/2
		g.renderSprite(enemy.Sprite, drawX, drawY)
		maxHealth := 100 + g.currentWaveNum*20
		healthPercentage := float64(enemy.Health) / float64(maxHealth)
		g.ctx.Set("fillStyle", "red")
		g.ctx.Call("fillRect", drawX, drawY-5, float64(enemy.Sprite.Width), 4)
		g.ctx.Set("fillStyle", "green")
		g.ctx.Call("fillRect", drawX, drawY-5, float64(enemy.Sprite.Width)*healthPercentage, 4)
	}

	for _, tower := range g.towers {
		// Draw tower base
		g.ctx.Set("fillStyle", "#4a4e69")
		g.ctx.Call("beginPath")
		g.ctx.Call("arc", tower.Position.X, tower.Position.Y, TileSize/2-4, 0, 2*math.Pi)
		g.ctx.Call("fill")

		// Draw tower gun
		switch tower.Type {
		case TowerMachineGun:
			g.ctx.Set("fillStyle", "#9a8c98")
			g.ctx.Call("beginPath")
			g.ctx.Call("arc", tower.Position.X, tower.Position.Y, TileSize/4, 0, 2*math.Pi)
			g.ctx.Call("fill")
		case TowerCannon:
			g.ctx.Set("fillStyle", "#6c757d")
			g.ctx.Call("beginPath")
			g.ctx.Call("arc", tower.Position.X, tower.Position.Y, TileSize/3, 0, 2*math.Pi)
			g.ctx.Call("fill")
		}

		// Draw level indicator
		g.ctx.Set("fillStyle", "#ffd700") // Gold color for level dots
		dotRadius := 2.0
		totalWidth := float64(tower.Level-1) * (2*dotRadius + 2)
		startX := tower.Position.X - totalWidth/2
		for i := 0; i < tower.Level; i++ {
			g.ctx.Call("beginPath")
			g.ctx.Call("arc", startX+float64(i)*(2*dotRadius+2), tower.Position.Y+TileSize/2-6, dotRadius, 0, 2*math.Pi)
			g.ctx.Call("fill")
		}

		// Draw attack line
		if tower.Target != nil && tower.FireCooldown > tower.FireRate-0.1 {
			g.ctx.Set("strokeStyle", "#ff0000")
			g.ctx.Set("lineWidth", 2)
			g.ctx.Call("beginPath")
			g.ctx.Call("moveTo", tower.Position.X, tower.Position.Y)
			g.ctx.Call("lineTo", tower.Target.Position.X, tower.Target.Position.Y)
			g.ctx.Call("stroke")
		}
	}

	g.renderUI()

	if g.gameState == StateWaveComplete {
		g.ctx.Set("fillStyle", "rgba(0, 0, 0, 0.5)")
		g.ctx.Call("fillRect", 0, 0, MapWidth*TileSize, MapHeight*TileSize)
		g.ctx.Set("fillStyle", "white")
		g.ctx.Set("font", "40px Arial")
		g.ctx.Set("textAlign", "center")
		g.ctx.Call("fillText", fmt.Sprintf("Wave %d Complete!", g.currentWaveNum+1), (MapWidth*TileSize)/2, (MapHeight*TileSize)/2)
		g.ctx.Set("font", "24px Arial")
		g.ctx.Call("fillText", "Click to Start Next Wave", (MapWidth*TileSize)/2, (MapHeight*TileSize)/2+40)
	}

	if g.gameState == StateGameOver {
		g.ctx.Set("fillStyle", "rgba(0, 0, 0, 0.7)")
		g.ctx.Call("fillRect", 0, 0, MapWidth*TileSize, MapHeight*TileSize)
		g.ctx.Set("fillStyle", "white")
		g.ctx.Set("font", "60px Arial")
		g.ctx.Set("textAlign", "center")
		g.ctx.Call("fillText", "Game Over", (MapWidth*TileSize)/2, (MapHeight*TileSize)/2)
		g.ctx.Set("font", "24px Arial")
		g.ctx.Call("fillText", "Click to Restart", (MapWidth*TileSize)/2, (MapHeight*TileSize)/2+40)
	}
}

func (g *Game) renderUI() {
	g.ctx.Set("fillStyle", "white")
	g.ctx.Set("font", "24px Arial")
	g.ctx.Set("textAlign", "left")
	g.ctx.Call("fillText", fmt.Sprintf("Money: %d", g.player.Money), 10, 30)
	g.ctx.Call("fillText", fmt.Sprintf("Lives: %d", g.player.Lives), 10, 60)
	g.ctx.Call("fillText", fmt.Sprintf("Wave: %d / %d", g.currentWaveNum+1, len(g.waves)), 10, 90)
	selectedTowerName := ""
	switch g.selectedTowerType {
	case TowerMachineGun:
		selectedTowerName = "Machine Gun"
	case TowerCannon:
		selectedTowerName = "Cannon"
	}
	g.ctx.Call("fillText", fmt.Sprintf("Selected (1, 2): %s", selectedTowerName), 10, 120)
}

// --- Helper functions (unchanged) ---
func (g *Game) renderMap() {
	for y := 0; y < g.gameMap.Height; y++ {
		for x := 0; x < g.gameMap.Width; x++ {
			switch g.gameMap.Data[y][x] {
			case TileGrass:
				g.ctx.Set("fillStyle", "#2a9d8f")
			case TilePath:
				g.ctx.Set("fillStyle", "#e9c46a")
			}
			g.ctx.Call("fillRect", x*TileSize, y*TileSize, TileSize, TileSize)
		}
	}
}
func (g *Game) renderSprite(sprite *Sprite, x, y float64) {
	jsData := js.Global().Get("Uint8Array").New(len(sprite.Data))
	js.CopyBytesToJS(jsData, sprite.Data)
	clampedData := js.Global().Get("Uint8ClampedArray").New(jsData)
	imageData := js.Global().Get("ImageData").New(clampedData, sprite.Width, sprite.Height)
	g.ctx.Call("putImageData", imageData, x, y)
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
