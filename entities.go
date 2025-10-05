package main

// --- Game State Enum ---
type GameState int

const (
	StatePlaying GameState = iota
	StateWaveComplete
	StateGameOver
)

// --- Tower Type Enum ---
type TowerType int

const (
	TowerMachineGun TowerType = iota
	TowerCannon
)

// --- Constants ---
const (
	TileSize     = 32
	MapWidth     = 20
	MapHeight    = 15
	TileGrass    = 0
	TilePath     = 1
	EnemyBounty  = 5
	InitialMoney = 100
	InitialLives = 20

	// Machine Gun Tower
	MachineGunCost     = 25
	MachineGunDamage   = 10
	MachineGunRange    = 100.0
	MachineGunFireRate = 0.5

	// Cannon Tower
	CannonCost     = 60
	CannonDamage   = 50
	CannonRange    = 120.0
	CannonFireRate = 1.5

	// Upgrade Stats
	UpgradeCostPerLevel   = 15
	UpgradeDamageBonus    = 5
	UpgradeRangeBonus     = 10.0
	MaxTowerLevel         = 5
)

// --- Structs ---

type Vec2D struct{ X, Y float64 }

type GameMap struct{ Width, Height int; Data [][]int }

type Sprite struct{ Width, Height int; Data []byte }

type Player struct{ Money, Lives int }

type Wave struct {
	EnemyCount    int
	SpawnInterval float64
}

type Enemy struct {
	Sprite          *Sprite
	Position        Vec2D
	Path            []Vec2D
	CurrentWaypoint int
	Speed           float64
	Health          int
}

type Tower struct {
	Type         TowerType
	Position     Vec2D
	Range        float64
	FireRate     float64
	FireCooldown float64
	Target       *Enemy
	Damage       int
	Level        int // Current level of the tower
}