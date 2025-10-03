/*
Project is written by Qichao Zhang
Course: COMP 426-CS1 2D Game Design F25 (Wednesday night)
*/

package main

import (
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/solarlune/resolv"

	"golang.org/x/image/colornames"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"

	_ "image/jpeg"
	_ "image/png"
)

type scrollVertical struct {
	// Background
	background      *ebiten.Image
	backgroundYView int

	// Aircraft
	weapon *ebiten.Image
	xloc   float64
	yloc   float64
	startX float64
	startY float64

	// Bullets
	bullet   *ebiten.Image
	bullets  []bullet
	shots    int
	shotsMax int

	// Birds
	birdImage []*birdPile
	birdRef   *ebiten.Image // create a reference bird image for generating new birds. Refer to update()

	// Score & font
	score     int
	font      font.Face
	gameState string

	// Audio
	audioContext *audio.Context
	fireSound    *audio.Player
}

type birdPile struct {
	pict  *ebiten.Image
	xBird float64
	yBird float64
}

type bullet struct {
	x, y  float64
	speed float64
}

// using Resolv Library to create convex polygon
func bulletRect(b bullet, scale float64, w, h int) *resolv.ConvexPolygon {
	return resolv.NewRectangle(b.x, b.y, float64(w)*scale, float64(h)*scale)
}

func birdRect(bp *birdPile, scale float64) *resolv.ConvexPolygon {
	return resolv.NewRectangle(bp.xBird, bp.yBird,
		float64(bp.pict.Bounds().Dx())*scale,
		float64(bp.pict.Bounds().Dy())*scale)
}

func aircraftRect(x, y float64, scale float64, w, h int) *resolv.ConvexPolygon {
	return resolv.NewRectangle(x, y, float64(w)*scale, float64(h)*scale)
}

func LoadFont(fontFile string, size float64) font.Face {
	fileHandle, err := os.Open(fontFile)
	if err != nil {
		log.Fatal("Failed to open font:", err)
	}

	fontData, err := io.ReadAll(fileHandle)
	if err != nil {
		log.Fatal("Failed to read font:", err)
	}

	ttFont, err := opentype.Parse(fontData)
	if err != nil {
		log.Fatal("Failed to parse font:", err)
	}

	fontFace, err := opentype.NewFace(ttFont, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatal("Failed to create font face:", err)
	}
	return fontFace
}

func LoadWav(name string, context *audio.Context) *audio.Player {
	file, err := os.Open(name)
	if err != nil {
		log.Fatal("Error loading sound:", err)
	}
	stream, err := wav.DecodeWithoutResampling(file)
	if err != nil {
		log.Fatal("Error decoding WAV:", err)
	}
	player, err := context.NewPlayer(stream)
	if err != nil {
		log.Fatal("Error creating audio player:", err)
	}
	return player
}

// --- Game Update ---
func (demo *scrollVertical) Update() error {
	// scroll background using y-axis
	backgroundHeight := demo.background.Bounds().Dy()
	maxY := backgroundHeight * 2                                         // scroll 2 times
	demo.backgroundYView -= 4                                            // scroll speed : 4 pixels per frame
	demo.backgroundYView = ((demo.backgroundYView % maxY) + maxY) % maxY // wrap around

	// Aircraft movement
	windowWidth := 700
	speed := 3.0
	scale := 0.1 //scale down the aircraft
	aircraftWidth := float64(demo.weapon.Bounds().Dx()) * scale

	// check if users pressed the left arrow key or A key
	if ebiten.IsKeyPressed(ebiten.KeyLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
		demo.xloc -= speed // move left by speed
		if demo.xloc < 0 {
			demo.xloc = 0
		} //don't let aircraft go off the screen, (0,0) is at the top left
	}

	// check if users pressed the right arrow key or D key
	if ebiten.IsKeyPressed(ebiten.KeyRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
		demo.xloc += speed // move right by speed
		if demo.xloc+aircraftWidth > float64(windowWidth) {
			demo.xloc = float64(windowWidth) - aircraftWidth
		} //don't let aircraft go off the screen
	}

	// Shooting
	bulletScale := 0.05
	// Countdown the cooldown timer every frame
	if demo.shots > 0 {
		demo.shots-- // Decrease by 1 each frame
	}

	// check if users pressed the space bar
	if ebiten.IsKeyPressed(ebiten.KeySpace) && demo.shots == 0 {
		bulletWidth := float64(demo.bullet.Bounds().Dx()) * bulletScale // scale down the bullet
		b := bullet{
			x:     demo.xloc + aircraftWidth/2 - bulletWidth/2, // bullets coming out from the center of the aircraft
			y:     demo.yloc,
			speed: 3,
		}
		demo.bullets = append(demo.bullets, b)
		demo.shots = demo.shotsMax // Reset cooldown to 15, refer to main()
		if demo.fireSound != nil {
			demo.fireSound.Rewind() // reset the sound to the beginning, so that sound will play again
			demo.fireSound.Play()
		}
	}

	// Move bullets upwards : Y increase going down since (0,0) is at the top left
	for i := 0; i < len(demo.bullets); i++ {
		demo.bullets[i].y -= demo.bullets[i].speed
	}

	// Move birds
	birdSpeed := 0.7
	for _, bp := range demo.birdImage {
		bp.yBird += birdSpeed // since birds are moving downward, we need the operation +=
	}

	// Aircraft vs birds
	aircraftW := demo.weapon.Bounds().Dx() // Get aircraft width in pixels
	aircraftH := demo.weapon.Bounds().Dy() // Get aircraft height in pixels
	birdScale := 0.05
	for _, bp := range demo.birdImage { //Loop through each bird
		//get aircraft position and size then check if there is a collision with birds
		if aircraftRect(demo.xloc, demo.yloc, scale, aircraftW, aircraftH).IsIntersecting(birdRect(bp, birdScale)) {
			demo.gameState = "gameover" // If collision detected, game over!
		}
	}

	// Bullets vs birds
	bulletW := demo.bullet.Bounds().Dx()     // get bullet width in pixels
	bulletH := demo.bullet.Bounds().Dy()     //get bullet height in pixels
	for i := 0; i < len(demo.bullets); i++ { //loop through each bullet
		b := demo.bullets[i]                                  //get the current bullet
		bRect := bulletRect(b, bulletScale, bulletW, bulletH) //get the bullet rectangle by its position and size
		hit := false                                          //set hit to false
		for j := 0; j < len(demo.birdImage); j++ {            //loop through each bird
			bp := demo.birdImage[j]                            //get the current bird
			if bRect.IsIntersecting(birdRect(bp, birdScale)) { //check if the bullet is colliding with the bird
				demo.birdImage = append(demo.birdImage[:j], demo.birdImage[j+1:]...) //remove the bird from the list
				demo.bullets = append(demo.bullets[:i], demo.bullets[i+1:]...)       //remove the bullet from the list
				demo.score++                                                         //add 1 point to the score
				i--                                                                  //decrement i to account for the removed bullet
				hit = true                                                           //set hit to true
				break                                                                //break out of the loop
			}
		}
		if hit {
			continue //continue to the next bullet
		}
	}

	// Spawn new birds
	spawnSpacing := 400
	maxBirds := 8     //maximal number of birds
	scrollAmount := 3 //scroll amount to generate birds
	if len(demo.birdImage) < maxBirds {
		if (demo.backgroundYView % spawnSpacing) < scrollAmount {
			birdWidth := float64(demo.birdRef.Bounds().Dx()) * birdScale
			xBird := rand.Float64() * (float64(windowWidth) - birdWidth)
			newBird := &birdPile{
				pict: demo.birdRef,
				// <-- reference bird image. load bird.png -->create 5 birds --> save "bird" as a reference
				// birds get shot --> remove --> add new bird
				xBird: xBird,
				yBird: float64(-(20 + rand.Intn(50))),
			}
			demo.birdImage = append(demo.birdImage, newBird)
		}
	}

	// Remove birds below screen
	windowHeight := 900
	var remainingBirds []*birdPile
	for _, bp := range demo.birdImage {
		if bp.yBird <= float64(windowHeight) {
			remainingBirds = append(remainingBirds, bp)
		} else {
			demo.score--
		}
	}
	demo.birdImage = remainingBirds

	// Handle game states
	if demo.gameState == "start" {
		x, y := ebiten.CursorPosition() //the position of the mouse
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			if x >= 300 && x <= 500 && y >= 430 && y <= 480 { //if the mouse is in the start button area, (300,430) to (500,480)
				demo.gameState = "playing"
			}
		}
		return nil
	}

	if demo.gameState == "gameover" {
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			demo.score = 0
			demo.gameState = "start"
			demo.xloc = demo.startX //reset aircraft position
			demo.yloc = demo.startY
		}
		return nil
	}

	return nil
}

// --- Draw ---
func (demo *scrollVertical) Draw(screen *ebiten.Image) {
	if demo.gameState == "start" {
		text.Draw(screen, "Start Game", demo.font, 300, 450, colornames.Yellow)
		text.Draw(screen, "How to Play: Arrow keys to move (A/D)", demo.font, 10, 30, colornames.White)
		text.Draw(screen, "Press Space to fire", demo.font, 10, 60, colornames.White)
		text.Draw(screen, "Enemies get pass will cost point", demo.font, 10, 90, colornames.White)
		return
	}

	if demo.gameState == "gameover" {
		text.Draw(screen, "Game Over", demo.font, 330, 420, colornames.Red)
		return
	}

	// Background
	const repeat = 3
	drawOps := ebiten.DrawImageOptions{}
	backgroundHeight := demo.background.Bounds().Dy()
	for count := 0; count < repeat; count++ {
		drawOps.GeoM.Reset()
		y := float64(backgroundHeight*count) - float64(demo.backgroundYView)
		drawOps.GeoM.Translate(0, y)
		screen.DrawImage(demo.background, &drawOps)
	}

	// Score
	text.Draw(screen, fmt.Sprintf("Score: %d", demo.score), demo.font, 10, 20, colornames.White)

	// Aircraft
	drawOps.GeoM.Reset()
	scale := 0.1
	drawOps.GeoM.Scale(scale, scale)
	drawOps.GeoM.Translate(demo.xloc, demo.yloc) // aircraft position
	screen.DrawImage(demo.weapon, &drawOps)

	// Bullets
	for _, b := range demo.bullets {
		drawOps := ebiten.DrawImageOptions{}
		scale := 0.05
		drawOps.GeoM.Scale(scale, scale)
		drawOps.GeoM.Translate(b.x, b.y) // bullet position
		screen.DrawImage(demo.bullet, &drawOps)
	}

	// Birds
	for _, pile := range demo.birdImage {
		drawOps := ebiten.DrawImageOptions{}
		scale = 0.05
		drawOps.GeoM.Scale(scale, scale)
		drawOps.GeoM.Translate(pile.xBird, pile.yBird) // bird position
		screen.DrawImage(pile.pict, &drawOps)
	}
}

// --- Layout ---
func (demo *scrollVertical) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return outsideWidth, outsideHeight
}

// --- Main ---
func main() {
	ebiten.SetWindowSize(700, 900)
	ebiten.SetWindowTitle("Shooting Game")

	backgroundPict, _, err := ebitenutil.NewImageFromFile("background_universe.jpg")
	weaponPict, _, err := ebitenutil.NewImageFromFile("aircraft.png")
	bulletPict, _, err := ebitenutil.NewImageFromFile("bullet.png")
	bird, _, err := ebitenutil.NewImageFromFile("bird.png")

	if err != nil {
		fmt.Println("Unable to load images:", err)
	}

	//calculate the scale of the aircraft
	aw, ah := weaponPict.Bounds().Dx(), weaponPict.Bounds().Dy()
	scale := 0.5
	scaledW := float64(aw) * scale
	scaledH := float64(ah) * scale

	//center the aircraft at the bottom of the screen
	startX := (700-scaledW)/2 + 100
	startY := 900 - scaledH

	// Birds
	// Create a slice of birdPile
	birdPileSlice := []*birdPile{}
	birdScale := 0.05
	windowWidth := 700
	for i := 0; i < 5; i++ { // create 5 birds
		birdWidth := float64(bird.Bounds().Dx()) * birdScale         // scale down the bird
		xBird := rand.Float64() * (float64(windowWidth) - birdWidth) // random position
		yBird := float64(rand.Intn(500))
		birdPileSlice = append(birdPileSlice, &birdPile{ // append to the slice
			pict:  bird,
			xBird: xBird,
			yBird: yBird,
		})
	}

	// Font
	textFont := LoadFont("Square-Black.ttf", 24)

	// Audio
	audioContext := audio.NewContext(44100)
	fireSound := LoadWav("fire.wav.wav", audioContext)

	demo := scrollVertical{
		background:   backgroundPict,
		weapon:       weaponPict,
		bullet:       bulletPict,
		xloc:         startX,
		yloc:         startY,
		startX:       startX,
		startY:       startY,
		shots:        0,
		shotsMax:     15, // limit the cooldown to 15 frames
		birdImage:    birdPileSlice,
		font:         textFont,
		gameState:    "start",
		audioContext: audioContext,
		fireSound:    fireSound,
		birdRef:      bird, // reference bird image
	}

	if err := ebiten.RunGame(&demo); err != nil {
		fmt.Println("Failed to run game", err)
	}
}
