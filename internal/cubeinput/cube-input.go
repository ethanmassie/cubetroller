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
	if deadzone <= 0 {
		deadzone = DEFAULT_DEADZONE
	}

	qX := float32(q.X)
	if qX < deadzone && qX > -deadzone {
		qX = 0
	}
	qY := float32(q.Y)
	if qY < deadzone && qY > -deadzone {
		qY = 0
	}

	x := qY / max
	y := -(qX / max)

	x = clampStickValue(x)
	y = clampStickValue(y)

	if x < deadzone && x > -deadzone {
		x = 0
	}
	if y < deadzone && y > -deadzone {
		y = 0
	}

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

func newGyroHandler(cfg config.GyroConfig) (func(h *CubeInputHandler, ev ganadapter.GyroEvent), error) {
	max := cfg.Max
	if max <= 0 {
		max = 0.5
	}
	switch cfg.Input {
	case config.GyroLeftStick:
		return func(h *CubeInputHandler, ev ganadapter.GyroEvent) {
			x, y := calculateStickDirection(ev.Quaternion, cfg.Deadzone, max)
			h.gamepadState.SetLeftStick(x, y)
		}, nil
	case config.GyroRightStick:
		return func(h *CubeInputHandler, ev ganadapter.GyroEvent) {
			x, y := calculateStickDirection(ev.Quaternion, cfg.Deadzone, max)
			h.gamepadState.SetRightStick(x, y)
		}, nil
	case config.GyroDPAD:
		cfg.X = "RIGHT"
		cfg.Y = "UP"
		cfg.NegX = "LEFT"
		cfg.NegY = "DOWN"
		fallthrough
	case config.GyroButtons:
		xBtn, ok := golibvirtualhid.ButtonNameMap[strings.ToUpper(cfg.X)]
		if !ok {
			return nil, errors.New("Unknown button " + cfg.X)
		}
		yBtn, ok := golibvirtualhid.ButtonNameMap[strings.ToUpper(cfg.Y)]
		if !ok {
			return nil, errors.New("Unknown button " + cfg.Y)
		}
		negXBtn, ok := golibvirtualhid.ButtonNameMap[strings.ToUpper(cfg.NegX)]
		if !ok {
			return nil, errors.New("Unknown button " + cfg.NegX)
		}
		negYBtn, ok := golibvirtualhid.ButtonNameMap[strings.ToUpper(cfg.NegY)]
		if !ok {
			return nil, errors.New("Unknown button " + cfg.NegY)
		}
		return func(h *CubeInputHandler, ev ganadapter.GyroEvent) {
			x, y := calculateStickDirection(ev.Quaternion, cfg.Deadzone, max)

			h.gamepadState.SetButton(xBtn, x > 0)
			h.gamepadState.SetButton(negXBtn, x < 0)
			h.gamepadState.SetButton(yBtn, y > 0)
			h.gamepadState.SetButton(negYBtn, y < 0)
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
