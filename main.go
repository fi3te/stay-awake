//go:build darwin

package main

/*
#cgo LDFLAGS: -framework ApplicationServices
#include <ApplicationServices/ApplicationServices.h>
*/
import "C"

import (
	"os"
	"os/signal"
	"syscall"
	"time"
)

func moveMouse(dx, dy C.CGFloat) {
	event := C.CGEventCreate(C.CGEventSourceRef(0))
	pos := C.CGEventGetLocation(event)
	C.CFRelease(C.CFTypeRef(event))

	newPos := C.CGPoint{
		x: pos.x + dx,
		y: pos.y + dy,
	}
	C.CGWarpMouseCursorPosition(newPos)
	C.CGAssociateMouseAndMouseCursorPosition(1)
}

func runUntilInterruption(interval time.Duration, callback func()) {
	interruptChan := make(chan os.Signal, 1)
	signal.Notify(interruptChan, os.Interrupt, syscall.SIGTERM)

	ticker := time.NewTicker(interval)

	callback()
	for {
		select {
		case <-ticker.C:
			callback()
		case <-interruptChan:
			return
		}
	}
}

func main() {
	xs := [8]int{1, -1, 0, 0, -1, 1, 0, 0}
	ys := [8]int{0, 0, -1, 1, 0, 0, 1, -1}
	c := len(xs)
	i := 0
	runUntilInterruption(3*time.Second, func() {
		moveMouse(C.CGFloat(xs[i]), C.CGFloat(ys[i]))
		i = (i + 1) % c
	})
}
