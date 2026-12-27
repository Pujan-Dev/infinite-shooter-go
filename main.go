package main

import (
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Bullet struct {
	x     float64
	y     float64
	speed float64
}

type Game struct {
	playerX float64
	playerY float64
	bullets []Bullet
}

func (g *Game) Update() error {
	speed := 4.0

	if ebiten.IsKeyPressed(ebiten.KeyW) {
		g.playerY -= speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		g.playerY += speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		g.playerX -= speed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		g.playerX += speed
	}

	// Shoot
	if ebiten.IsKeyPressed(ebiten.KeySpace) {
		g.bullets = append(g.bullets, Bullet{
			x:     g.playerX + 12,
			y:     g.playerY,
			speed: 7,
		})
	}

	// Move bullets
	for i := range g.bullets {
		g.bullets[i].y -= g.bullets[i].speed
	}

	// Remove bullets outside screen
	activeBullets := g.bullets[:0]

	for _, bullet := range g.bullets {
		if bullet.y > 0 {
			activeBullets = append(activeBullets, bullet)
		}
	}

	g.bullets = activeBullets

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{20, 20, 20, 255})

	// Player
	vector.DrawFilledRect(
		screen,
		float32(g.playerX),
		float32(g.playerY),
		30, 30,
		color.RGBA{50, 150, 255, 255},
		false,
	)

	// Bullets
	for _, bullet := range g.bullets {
		vector.DrawFilledRect(
			screen,
			float32(bullet.x),
			float32(bullet.y),
			5, 12,
			color.White,
			false,
		)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 800, 600
}

func main() {
	game := &Game{
		playerX: 385,
		playerY: 285,
	}

	ebiten.SetWindowSize(800, 600)
	ebiten.SetWindowTitle("Infinite Shooter")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
