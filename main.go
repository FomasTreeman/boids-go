package main

import (
	"image/color"
	"math"
	"math/rand"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 800
	screenHeight = 600
	numBoids     = 100
	maxSpeed     = 2.0
	maxForce     = 0.03
)

type Vector2 struct {
	X, Y float64
}

func (v Vector2) Add(other Vector2) Vector2 {
	return Vector2{v.X + other.X, v.Y + other.Y}
}

func (v Vector2) Sub(other Vector2) Vector2 {
	return Vector2{v.X - other.X, v.Y - other.Y}
}

func (v Vector2) Mul(scalar float64) Vector2 {
	return Vector2{v.X * scalar, v.Y * scalar}
}

func (v Vector2) Div(scalar float64) Vector2 {
	return Vector2{v.X / scalar, v.Y / scalar}
}

func (v Vector2) Magnitude() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func (v Vector2) Normalize() Vector2 {
	mag := v.Magnitude()
	if mag == 0 {
		return Vector2{0, 0}
	}
	return v.Div(mag)
}

func (v Vector2) Limit(max float64) Vector2 {
	if v.Magnitude() > max {
		return v.Normalize().Mul(max)
	}
	return v
}

type Boid struct {
	Position Vector2
	Velocity Vector2
	Size     float64
}

func NewBoid(x, y float64) *Boid {
	return &Boid{
		Position: Vector2{x, y},
		Velocity: Vector2{rand.Float64()*4 - 2, rand.Float64()*4 - 2},
		Size:     3,
	}
}

func (b *Boid) Update(boids []*Boid) {
	acceleration := b.flock(boids)
	b.Velocity = b.Velocity.Add(acceleration).Limit(maxSpeed)
	b.Position = b.Position.Add(b.Velocity)
	b.wrapEdges()
}

func (b *Boid) flock(boids []*Boid) Vector2 {
	sep := b.separate(boids)
	ali := b.align(boids)
	coh := b.cohesion(boids)

	sep = sep.Mul(1.5)
	ali = ali.Mul(1.0)
	coh = coh.Mul(1.0)

	return sep.Add(ali).Add(coh)
}

func (b *Boid) separate(boids []*Boid) Vector2 {
	desiredSeparation := 25.0
	steer := Vector2{0, 0}
	count := 0

	for _, other := range boids {
		d := b.Position.Sub(other.Position).Magnitude()
		if d > 0 && d < desiredSeparation {
			diff := b.Position.Sub(other.Position).Normalize().Div(d)
			steer = steer.Add(diff)
			count++
		}
	}

	if count > 0 {
		steer = steer.Div(float64(count))
		steer = steer.Normalize().Mul(maxSpeed)
		steer = steer.Sub(b.Velocity)
		steer = steer.Limit(maxForce)
	}
	return steer
}

func (b *Boid) align(boids []*Boid) Vector2 {
	neighborDist := 50.0
	sum := Vector2{0, 0}
	count := 0

	for _, other := range boids {
		d := b.Position.Sub(other.Position).Magnitude()
		if d > 0 && d < neighborDist {
			sum = sum.Add(other.Velocity)
			count++
		}
	}

	if count > 0 {
		sum = sum.Div(float64(count))
		sum = sum.Normalize().Mul(maxSpeed)
		steer := sum.Sub(b.Velocity)
		steer = steer.Limit(maxForce)
		return steer
	}
	return Vector2{0, 0}
}

func (b *Boid) cohesion(boids []*Boid) Vector2 {
	neighborDist := 50.0
	sum := Vector2{0, 0}
	count := 0

	for _, other := range boids {
		d := b.Position.Sub(other.Position).Magnitude()
		if d > 0 && d < neighborDist {
			sum = sum.Add(other.Position)
			count++
		}
	}

	if count > 0 {
		sum = sum.Div(float64(count))
		return b.seek(sum)
	}
	return Vector2{0, 0}
}

func (b *Boid) seek(target Vector2) Vector2 {
	desired := target.Sub(b.Position)
	desired = desired.Normalize().Mul(maxSpeed)
	steer := desired.Sub(b.Velocity)
	steer = steer.Limit(maxForce)
	return steer
}

func (b *Boid) wrapEdges() {
	if b.Position.X < 0 {
		b.Position.X = screenWidth
	}
	if b.Position.X > screenWidth {
		b.Position.X = 0
	}
	if b.Position.Y < 0 {
		b.Position.Y = screenHeight
	}
	if b.Position.Y > screenHeight {
		b.Position.Y = 0
	}
}

type Game struct {
	boids []*Boid
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		os.Exit(0)
	}
	
	for _, boid := range g.boids {
		boid.Update(g.boids)
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
screen.Fill(color.RGBA{0x00, 0x00, 0x00, 0xff})

	for _, boid := range g.boids {
		x := float32(boid.Position.X)
		y := float32(boid.Position.Y)
		
		vector.DrawFilledCircle(screen, x, y, float32(boid.Size), color.RGBA{0xff, 0xff, 0xff, 0xff}, true)
		
		vx := float32(boid.Velocity.X * 10)
		vy := float32(boid.Velocity.Y * 10)
		vector.StrokeLine(screen, x, y, x+vx, y+vy, 1, color.RGBA{0x7f, 0x7f, 0xff, 0xff}, true)
	}

	ebitenutil.DebugPrint(screen, "BOIDS Simulator - Press ESC to quit")
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	game := &Game{
		boids: make([]*Boid, numBoids),
	}

	for i := 0; i < numBoids; i++ {
		game.boids[i] = NewBoid(
			rand.Float64()*screenWidth,
			rand.Float64()*screenHeight,
		)
	}

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("BOIDS Simulator")

	if err := ebiten.RunGame(game); err != nil {
		panic(err)
	}
}