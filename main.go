package main

import (
	"time"

	"github.com/gdamore/tcell/v2"
)

func main() {
	// Initialize screen
	s, err := tcell.NewScreen()
	if err != nil {
		panic(err)
	}
	if err := s.Init(); err != nil {
		panic(err)
	}
	defer s.Fini()

	// Set default style
	defStyle := tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorWhite)
	s.SetStyle(defStyle)

	// Sprite position
	x, y := 10, 10
	dx := 1 // direction

	// Quit channel - a pipe for signaling between goroutines
	quit := make(chan struct{})

	// Event handler goroutine - runs in parallel to handle input
	go func() {
		for {
			ev := s.PollEvent() // BLOCKS here waiting for events (keypresses, resize, etc)
			switch ev := ev.(type) {
			case *tcell.EventKey:
				if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC {
					close(quit) // Signal main loop to exit via channel
					return
				}
			case *tcell.EventResize:
				s.Sync()
			}
		}
	}()

	// Main render loop
	ticker := time.NewTicker(100 * time.Millisecond) // Slowed down to reduce tearing
	defer ticker.Stop()

	for {
		select {
		case <-quit: // Check if event handler signaled us to quit
			return
		case <-ticker.C: // Fires every 100ms
			// Get screen dimensions
			width, _ := s.Size()

			// Update sprite position
			x += dx
			if x >= width-5 || x <= 0 {
				dx = -dx // bounce back
			}

			// Clear and redraw everything in one batch
			s.Clear()

			// Draw sprite (a simple spaceship: <=>)
			sprite := "<==>\ndskfjksdjflskdjflsdkj"
			spriteStyle := tcell.StyleDefault.Foreground(tcell.ColorYellow).Background(tcell.ColorBlack)

			for i, ch := range sprite {
				s.SetContent(x+i, y, ch, nil, spriteStyle)
			}

			// Draw instructions
			msg := "Press ESC to quit"
			for i, ch := range msg {
				s.SetContent(i, 0, ch, nil, defStyle)
			}

			// Show commits all changes to screen at once
			s.Show()
		}
	}
}
