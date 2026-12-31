package golibvirtualhid

import (
	"fmt"

	swig "github.com/ethanmassie/cubetroller/pkg/golibvirtualhid/internal/swig"
)

// Gamepad is a platform virtual gamepad.
type Gamepad struct {
	native swig.Gamepad
}

// DeviceID returns the library-assigned device ID.
func (g *Gamepad) DeviceID() uint64 {
	return swig.GoGamepadDeviceID(g.native)
}

// IsOpen reports whether the gamepad is open.
func (g *Gamepad) IsOpen() bool {
	return g.native.Is_open()
}

// DeviceNodeCount returns the number of device nodes reported by the backend.
func (g *Gamepad) DeviceNodeCount() uint64 {
	return swig.GoGamepadDeviceNodeCount(g.native)
}

// Submit sends state to the virtual gamepad.
func (g *Gamepad) Submit(state *GamepadState) error {
	if g == nil || g.native == nil || g.native.Swigcptr() == 0 {
		return fmt.Errorf("submit gamepad state: gamepad is closed")
	}
	if state == nil || state.native == nil || state.native.Swigcptr() == 0 {
		return fmt.Errorf("submit gamepad state: state is nil")
	}

	return checkStatus("submit gamepad state", g.native.Submit(state.native))
}

// Close closes and releases the gamepad.
func (g *Gamepad) Close() error {
	if g == nil || g.native == nil || g.native.Swigcptr() == 0 {
		return nil
	}

	status := g.native.Close()
	swig.DeleteGamepad(g.native)
	g.native = nil
	return checkStatus("close gamepad", status)
}
