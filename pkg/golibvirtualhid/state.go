package golibvirtualhid

import (
	"fmt"

	swig "github.com/ethanmassie/cubetroller/pkg/golibvirtualhid/internal/swig"
)

// GamepadState contains button, stick, and trigger values.
type GamepadState struct {
	native swig.GamepadState
}

// NewGamepadState creates a neutral gamepad state.
func NewGamepadState() (*GamepadState, error) {
	state := swig.NewGamepadState()
	if state == nil || state.Swigcptr() == 0 {
		return nil, fmt.Errorf("create gamepad state")
	}
	return &GamepadState{native: state}, nil
}

// SetButton sets the pressed state of a button.
func (s *GamepadState) SetButton(button GamepadButton, pressed bool) {
	s.native.GetButtons().Set(button.native(), pressed)
}

func (s *GamepadState) IsButtonPressed(button GamepadButton) bool {
	return s.native.GetButtons().Test(button.native())
}

// SetLeftStick sets the normalized left-stick axes, typically in [-1, 1].
func (s *GamepadState) SetLeftStick(x, y float32) {
	stick := s.native.GetLeft_stick()
	stick.SetX(x)
	stick.SetY(y)
}

// SetRightStick sets the normalized right-stick axes, typically in [-1, 1].
func (s *GamepadState) SetRightStick(x, y float32) {
	stick := s.native.GetRight_stick()
	stick.SetX(x)
	stick.SetY(y)
}

// SetLeftTrigger sets the normalized left-trigger value in [0, 1].
func (s *GamepadState) SetLeftTrigger(value float32) {
	s.native.SetLeft_trigger(value)
}

func (s *GamepadState) GetLeftTriggerValue() float32 {
	return s.native.GetLeft_trigger()
}

// SetRightTrigger sets the normalized right-trigger value in [0, 1].
func (s *GamepadState) SetRightTrigger(value float32) {
	s.native.SetRight_trigger(value)
}

func (s *GamepadState) GetRightTriggerValue() float32 {
	return s.native.GetRight_trigger()
}

// Close releases the state.
func (s *GamepadState) Close() {
	if s == nil || s.native == nil || s.native.Swigcptr() == 0 {
		return
	}
	swig.DeleteGamepadState(s.native)
	s.native = nil
}
