package golibvirtualhid

import swig "github.com/ethanmassie/cubetroller/pkg/golibvirtualhid/internal/swig"

// GamepadButton identifies a gamepad button.
type GamepadButton int

const (
	ButtonA GamepadButton = iota
	ButtonB
	ButtonX
	ButtonY
	ButtonBack
	ButtonStart
	ButtonGuide
	ButtonLeftStick
	ButtonRightStick
	ButtonLeftShoulder
	ButtonRightShoulder
	ButtonDPadUp
	ButtonDPadDown
	ButtonDPadLeft
	ButtonDPadRight
)

func (b GamepadButton) native() swig.LvhGamepadButton {
	switch b {
	case ButtonA:
		return swig.GamepadButton_a
	case ButtonB:
		return swig.GamepadButton_b
	case ButtonX:
		return swig.GamepadButton_x
	case ButtonY:
		return swig.GamepadButton_y
	case ButtonBack:
		return swig.GamepadButton_back
	case ButtonStart:
		return swig.GamepadButton_start
	case ButtonGuide:
		return swig.GamepadButton_guide
	case ButtonLeftStick:
		return swig.GamepadButton_left_stick
	case ButtonRightStick:
		return swig.GamepadButton_right_stick
	case ButtonLeftShoulder:
		return swig.GamepadButton_left_shoulder
	case ButtonRightShoulder:
		return swig.GamepadButton_right_shoulder
	case ButtonDPadUp:
		return swig.GamepadButton_dpad_up
	case ButtonDPadDown:
		return swig.GamepadButton_dpad_down
	case ButtonDPadLeft:
		return swig.GamepadButton_dpad_left
	case ButtonDPadRight:
		return swig.GamepadButton_dpad_right
	default:
		return -1
	}
}
