package main

import (
	"syscall/js"
	"time"
)

func main() {
	// 1. Create a new game instance.
	game := NewGame()

	// 2. Set up event handlers.
	game.canvas.Call("addEventListener", "mousedown", js.FuncOf(game.mouseClickHandler))
	// Listen for keyboard events on the global document object.
	game.document.Call("addEventListener", "keydown", js.FuncOf(game.keyPressHandler))


	// 3. Set up the main game loop.
	var renderFrame js.Func
	renderFrame = js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		now := time.Now()
		dt := now.Sub(game.lastFrame).Seconds()
		game.lastFrame = now

		game.Update(dt)
		game.Render()

		game.window.Call("requestAnimationFrame", renderFrame)
		return nil
	})
	defer renderFrame.Release()

	// Start the game loop.
	game.window.Call("requestAnimationFrame", renderFrame)

	// Prevent the Go program from exiting.
	<-make(chan bool)
}
