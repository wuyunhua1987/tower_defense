package main

import (
	"fmt"
	"math"
	"syscall/js"
	"time"
)

// Game holds all the state for our game.
type Game struct {
	window   js.Value
	document js.Value
	canvas   js.Value
	ctx      js.Value

	gameMap     *GameMap
	enemies     []*Enemy
	towers      []*Tower
	player      *Player
	lastFrame   time.Time
	enemySprite *Sprite
	gamePath    []Vec2D
	gameState   GameState

	waves             []Wave
	currentWaveNum    int
	spawnTimer        float64
	enemiesToSpawn    int
	selectedTowerType TowerType
}

// NewGame creates a new game object and initializes it.
func NewGame() *Game {
	g := &Game{}
	g.window = js.Global()
	g.document = g.window.Get("document")
	g.canvas = g.document.Call("getElementById", "gameCanvas")
	g.ctx = g.canvas.Call("getContext", "2d")
	g.canvas.Set("width", MapWidth*TileSize)
	g.canvas.Set("height", MapHeight*TileSize)
	g.gameMap = NewGameMap()
	g.gamePath = createPathFromMap(g.gameMap)
	g.enemySprite = NewEnemySprite()
	g.lastFrame = time.Now()
	g.selectedTowerType = TowerMachineGun
	g.waves = []Wave{
		{EnemyCount: 5, SpawnInterval: 1.0}, {EnemyCount: 10, SpawnInterval: 0.8},
		{EnemyCount: 15, SpawnInterval: 0.6}, {EnemyCount: 20, SpawnInterval: 0.5},
	}
	g.setupGame()
	return g
}

// setupGame resets the game to its initial state.
func (g *Game) setupGame() {
	g.player = &Player{Money: InitialMoney, Lives: InitialLives}
	g.towers = make([]*Tower, 0)
	g.enemies = make([]*Enemy, 0)
	g.currentWaveNum = -1
	g.startNextWave()
}

// startNextWave prepares for the next wave.
func (g *Game) startNextWave() {
	g.currentWaveNum++
	if g.currentWaveNum >= len(g.waves) {
		fmt.Println("You defeated all waves!")
		g.currentWaveNum = len(g.waves) - 1
	}
	currentWave := g.waves[g.currentWaveNum]
	g.enemiesToSpawn = currentWave.EnemyCount
	g.spawnTimer = currentWave.SpawnInterval
	g.gameState = StatePlaying
}

// --- Event Handlers ---

func (g *Game) keyPressHandler(this js.Value, args []js.Value) interface{} {
	key := args[0].Get("key").String()
	switch key {
	case "1":
		g.selectedTowerType = TowerMachineGun
	case "2":
		g.selectedTowerType = TowerCannon
	}
	return nil
}

func (g *Game) mouseClickHandler(this js.Value, args []js.Value) interface{} {
	if g.gameState == StateGameOver {
		g.setupGame(); return nil
	}
	if g.gameState == StateWaveComplete {
		g.startNextWave(); return nil
	}

	mouseX := args[0].Get("offsetX").Float()
	mouseY := args[0].Get("offsetY").Float()
	tileX, tileY := int(mouseX/TileSize), int(mouseY/TileSize)

	if tileX < 0 || tileX >= MapWidth || tileY < 0 || tileY >= MapHeight {
		return nil
	}

	for _, tower := range g.towers {
		towerTileX := int(tower.Position.X / TileSize)
		towerTileY := int(tower.Position.Y / TileSize)
		if towerTileX == tileX && towerTileY == tileY {
			g.upgradeTower(tower)
			return nil
		}
	}

	if g.gameMap.Data[tileY][tileX] == TileGrass {
		g.buildTower(tileX, tileY)
	}
	return nil
}

// --- Game Logic ---

func (g *Game) upgradeTower(tower *Tower) {
	if tower.Level >= MaxTowerLevel {
		return
	}
	upgradeCost := UpgradeCostPerLevel * (tower.Level + 1)
	if g.player.Money < upgradeCost {
		return
	}
	g.player.Money -= upgradeCost
	tower.Level++
	tower.Damage += UpgradeDamageBonus
	tower.Range += UpgradeRangeBonus
}

func (g *Game) buildTower(tileX, tileY int) {
	cost := 0
	switch g.selectedTowerType {
	case TowerMachineGun:
		cost = MachineGunCost
	case TowerCannon:
		cost = CannonCost
	}
	if g.player.Money < cost {
		return
	}
	g.player.Money -= cost
	newTower := &Tower{
		Position: Vec2D{X: (float64(tileX) + 0.5) * TileSize, Y: (float64(tileY) + 0.5) * TileSize},
		Type:     g.selectedTowerType,
		Level:    1,
	}
	switch g.selectedTowerType {
	case TowerMachineGun:
		newTower.Damage = MachineGunDamage
		newTower.Range = MachineGunRange
		newTower.FireRate = MachineGunFireRate
	case TowerCannon:
		newTower.Damage = CannonDamage
		newTower.Range = CannonRange
		newTower.FireRate = CannonFireRate
	}
	g.towers = append(g.towers, newTower)
}

func (g *Game) spawnEnemy() {
	newEnemy := &Enemy{
		Sprite:          g.enemySprite, Path: g.gamePath, CurrentWaypoint: 1,
		Speed:  1.5 + float64(g.currentWaveNum)*0.2,
		Health: 100 + g.currentWaveNum*20,
	}
	newEnemy.Position = g.gamePath[0]
	g.enemies = append(g.enemies, newEnemy)
}

// playSound is a helper to call the global JS function
func playSound(name string) {
	js.Global().Call("playSound", name)
}

func (g *Game) Update(dt float64) {
	if g.gameState != StatePlaying {
		return
	}
	if g.enemiesToSpawn > 0 {
		g.spawnTimer -= dt
		if g.spawnTimer <= 0 {
			g.spawnEnemy()
			g.enemiesToSpawn--
			if g.enemiesToSpawn > 0 {
				g.spawnTimer = g.waves[g.currentWaveNum].SpawnInterval
			}
		}
	}
	survivingEnemies := make([]*Enemy, 0, len(g.enemies))
	for _, enemy := range g.enemies {
		if enemy.Health <= 0 {
			g.player.Money += EnemyBounty
			playSound("explosion") // Play explosion sound on kill
			continue
		}
		if enemy.CurrentWaypoint >= len(enemy.Path) {
			g.player.Lives--
			if g.player.Lives <= 0 {
				g.player.Lives = 0
				g.gameState = StateGameOver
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
	g.enemies = survivingEnemies
	for _, tower := range g.towers {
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
			for _, enemy := range g.enemies {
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
			playSound("laser") // Play laser sound on fire
		}
	}
	if len(g.enemies) == 0 && g.enemiesToSpawn == 0 {
		g.gameState = StateWaveComplete
	}
}