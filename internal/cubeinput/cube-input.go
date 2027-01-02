package cubeinput

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/ethanmassie/cubetroller/internal/config"
	"github.com/ethanmassie/cubetroller/pkg/ganadapter"
	"github.com/ethanmassie/cubetroller/pkg/golibvirtualhid"
)

const DEFAULT_DEADZONE = 0.1
const DEFAULT_PRESS_DURATION = 250

type CubeInputHandler struct {
	gamepad        *golibvirtualhid.Gamepad
	gamepadState   *golibvirtualhid.GamepadState
	gyroHandler    func(h *CubeInputHandler, ev ganadapter.GyroEvent)
	moveHandlerMap map[string]func(h *CubeInputHandler)
	mu             sync.Mutex
}

func NewCubeInputHandler(cfg config.GamepadConfig) (*CubeInputHandler, error) {
	runtime, err := golibvirtualhid.NewRuntime()
	if err != nil {
		return nil, err
	}

	gamepad, err := runtime.NewXbox360Gamepad()
	if err != nil {
		return nil, err
	}

	state, err := golibvirtualhid.NewGamepadState()
	if err != nil {
		return nil, err
	}

	defaultPressDuration := cfg.DefaultPressDuration
	if defaultPressDuration <= 0 {
		defaultPressDuration = DEFAULT_PRESS_DURATION
	}

	moveHandlerMap := make(map[string]func(h *CubeInputHandler))
	for _, button := range cfg.Buttons {
		handler, err := newMoveHandler(button, defaultPressDuration)
		if err != nil {
			return nil, err
		}

		moveHandlerMap[button.Move] = handler
	}

	gyroHandler, err := newGyroHandler(cfg.Gyro)
	if err != nil {
		return nil, err
	}

	return &CubeInputHandler{
		moveHandlerMap: moveHandlerMap,
		gyroHandler:    gyroHandler,
		gamepad:        gamepad,
		gamepadState:   state,
	}, nil
}

func boolToFloat(b bool) float32 {
	if b {
		return 1.0
	}

	return 0.0
}

func newMoveHandler(cfg config.ButtonConfig, defaultPressDuration int) (func(h *CubeInputHandler), error) {
	// function for updating the button state. this varies based on the button since triggers are analog and use floats
	var updateState func(h *CubeInputHandler, pressed bool)
	var isPressed func(h *CubeInputHandler) bool
	switch strings.ToUpper(cfg.Button) {
	case "LT":
		updateState = func(h *CubeInputHandler, pressed bool) {
			h.gamepadState.SetLeftTrigger(boolToFloat(pressed))
		}
		isPressed = func(h *CubeInputHandler) bool {
			return h.gamepadState.GetLeftTriggerValue() > 0
		}
	case "RT":
		updateState = func(h *CubeInputHandler, pressed bool) {
			h.gamepadState.SetRightTrigger(boolToFloat(pressed))
		}
		isPressed = func(h *CubeInputHandler) bool {
			return h.gamepadState.GetRightTriggerValue() > 0
		}
	default:
		buttonId, ok := golibvirtualhid.ButtonNameMap[strings.ToUpper(cfg.Button)]
		if !ok {
			return nil, errors.New("Unknown button " + cfg.Button)
		}
		updateState = func(h *CubeInputHandler, pressed bool) {
			h.gamepadState.SetButton(buttonId, pressed)
		}
		isPressed = func(h *CubeInputHandler) bool {
			return h.gamepadState.IsButtonPressed(buttonId)
		}
	}

	switch cfg.Type {
	case config.ButtonPress:
		var timer *time.Timer
		var generation uint64
		pressDuration := cfg.PressDuration
		if pressDuration <= 0 {
			pressDuration = defaultPressDuration
		}

		timeout := time.Duration(pressDuration) * time.Millisecond
		return func(h *CubeInputHandler) {
			updateState(h, true)

			generation++
			currentGeneration := generation
			if timer != nil {
				timer.Stop()
			}

			timer = time.AfterFunc(timeout, func() {
				h.mu.Lock()
				defer h.mu.Unlock()

				// Ignore a timeout from a press that has since been extended.
				if currentGeneration != generation {
					return
				}

				updateState(h, false)
				if err := h.gamepad.Submit(h.gamepadState); err != nil {
					fmt.Printf("Failed to submit button release: %v\n", err)
				}
			})
		}, nil

	case config.ButtonToggle:
		return func(h *CubeInputHandler) {
			updateState(h, !isPressed(h))
		}, nil
	}

	return nil, fmt.Errorf("Unknown type %d", cfg.Type)
}

func calculateStickDirection(q ganadapter.Quaternion, deadzone float32, max float32) (float32, float32) {
	x := calculateVelocity(float32(q.Y), max, deadzone)
	y := calculateVelocity(-float32(q.X), max, deadzone)

	return float32(x), float32(y)
}

func clampStickValue(value float32) float32 {
	if value > 1 {
		return 1
	}
	if value < -1 {
		return -1
	}
	return value
}

func calculateVelocity(value float32, max float32, deadzone float32) float32 {
	if value < deadzone && value > -deadzone {
		value = 0
	}

	return clampStickValue(value / max)
}

func getGyroButtonPresser(buttonName string, max float32, deadzone float32) (func(h *CubeInputHandler, velocity float32, positive bool), error) {
	if buttonName == "RT" || buttonName == "LT" {
		return func(h *CubeInputHandler, velocity float32, positive bool) {
			if positive && velocity < 0 || !positive && velocity > 0 {
				velocity = 0
			}

			if velocity < 0 {
				velocity = -velocity
			}

			if buttonName == "RT" {
				h.gamepadState.SetRightTrigger(velocity)
			} else {
				h.gamepadState.SetLeftTrigger(velocity)
			}
		}, nil
	}

	buttonId, ok := golibvirtualhid.ButtonNameMap[strings.ToUpper(buttonName)]
	if !ok {
		return nil, errors.New("Unknown button " + buttonName)
	}
	return func(h *CubeInputHandler, velocity float32, positive bool) {
		h.gamepadState.SetButton(buttonId, positive && velocity > 0 || !positive && velocity < 0)
	}, nil
}

func newGyroHandler(cfg config.GyroConfig) (func(h *CubeInputHandler, ev ganadapter.GyroEvent), error) {
	max := cfg.Max
	if max <= 0 {
		max = 0.5
	}
	deadzone := cfg.Deadzone
	if deadzone <= 0 {
		deadzone = DEFAULT_DEADZONE
	}

	switch cfg.Input {
	case config.GyroLeftStick:
		return func(h *CubeInputHandler, ev ganadapter.GyroEvent) {
			x, y := calculateStickDirection(ev.Quaternion, deadzone, max)
			h.gamepadState.SetLeftStick(x, y)
		}, nil
	case config.GyroRightStick:
		return func(h *CubeInputHandler, ev ganadapter.GyroEvent) {
			x, y := calculateStickDirection(ev.Quaternion, deadzone, max)
			h.gamepadState.SetRightStick(x, y)
		}, nil
	case config.GyroDPAD:
		cfg.X = "RIGHT"
		cfg.Y = "UP"
		cfg.NegX = "LEFT"
		cfg.NegY = "DOWN"
		fallthrough
	case config.GyroButtons:
		xBtn, err := getGyroButtonPresser(cfg.X, max, deadzone)
		if err != nil {
			return nil, err
		}
		yBtn, err := getGyroButtonPresser(cfg.Y, max, deadzone)
		if err != nil {
			return nil, err
		}
		negXBtn, err := getGyroButtonPresser(cfg.NegX, max, deadzone)
		if err != nil {
			return nil, err
		}
		negYBtn, err := getGyroButtonPresser(cfg.NegY, max, deadzone)
		if err != nil {
			return nil, err
		}
		return func(h *CubeInputHandler, ev ganadapter.GyroEvent) {
			x, y := calculateStickDirection(ev.Quaternion, cfg.Deadzone, max)

			xBtn(h, x, true)
			negXBtn(h, x, false)
			yBtn(h, y, true)
			negYBtn(h, y, false)
		}, nil
	}

	return nil, nil
}

func (h *CubeInputHandler) HandleMoveEvents(evs []ganadapter.MoveEvent) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	for _, ev := range evs {
		handler := h.moveHandlerMap[ev.Name]
		if handler == nil {
			return nil
		}

		handler(h)
	}

	return h.gamepad.Submit(h.gamepadState)
}

func (h *CubeInputHandler) HandleGyroEvent(ev ganadapter.GyroEvent) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.gyroHandler == nil {
		return nil
	}

	h.gyroHandler(h, ev)
	return h.gamepad.Submit(h.gamepadState)
}
