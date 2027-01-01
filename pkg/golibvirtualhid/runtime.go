package golibvirtualhid

import (
	"fmt"

	swig "github.com/ethanmassie/cubetroller/pkg/golibvirtualhid/internal/swig"
)

// Runtime manages virtual devices created by libvirtualhid.
type Runtime struct {
	native swig.Runtime
}

// NewRuntime creates a runtime using the platform's default backend.
func NewRuntime() (*Runtime, error) {
	r := swig.GoCreateRuntime()
	if r == nil || r.Swigcptr() == 0 {
		return nil, fmt.Errorf("create libvirtualhid runtime")
	}
	return &Runtime{native: r}, nil
}

// BackendName returns the selected backend's name.
func (r *Runtime) BackendName() string {
	return r.native.Capabilities().GetBackend_name()
}

// SupportsVirtualHID reports whether the selected backend supports virtual HID.
func (r *Runtime) SupportsVirtualHID() bool {
	return r.native.Capabilities().GetSupports_virtual_hid()
}

// SupportsGamepad reports whether the selected backend supports gamepads.
func (r *Runtime) SupportsGamepad() bool {
	return r.native.Capabilities().GetSupports_gamepad()
}

// NewXbox360Gamepad creates an Xbox 360-profile gamepad.
func (r *Runtime) NewXbox360Gamepad() (*Gamepad, error) {
	profile := swig.Xbox_360()
	defer swig.DeleteDeviceProfile(profile)

	result := swig.GoCreateGamepad(r.native, profile)
	if result == nil || result.Swigcptr() == 0 {
		return nil, fmt.Errorf("create Xbox 360 gamepad")
	}
	defer swig.DeleteGamepadCreationResult(result)

	status := result.GetStatus()
	if !status.Ok() {
		return nil, statusError("create Xbox 360 gamepad", status)
	}

	gamepad := swig.GoReleaseGamepad(result)
	if gamepad == nil || gamepad.Swigcptr() == 0 {
		return nil, fmt.Errorf("create Xbox 360 gamepad: library returned a null device")
	}
	return &Gamepad{native: gamepad}, nil
}

// Close releases the runtime.
func (r *Runtime) Close() {
	if r == nil || r.native == nil || r.native.Swigcptr() == 0 {
		return
	}
	r.native.Close_all()
	swig.DeleteRuntime(r.native)
	r.native = nil
}
