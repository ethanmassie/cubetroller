package cubeinput

import (
	"errors"
	"fmt"

	"github.com/ethanmassie/cubetroller/pkg/ganadapter"
	"github.com/go-vgo/robotgo"
)

type CubeInputType int64

const (
	// Single press of a key
	KEY_TAP CubeInputType = iota
	// Hold a key and release it on the next move
	KEY_TOGGLE
	// Tap the mouse button
	MOUSE_TAP
	// Hold the mouse button and release it on the next move
	MOUSE_TOGGLE
	// Move the mouse (not implemented)
	MOUSE_MOVE
)

type CubeInput struct {
	Type CubeInputType
	// name of key or mouse button to press
	Input string
}

type GyroMapping struct {
	Deadzone float64
	Up       string
	Down     string
	Left     string
	Right    string
}

type CubeInputConfig struct {
	Name string
	Gyro GyroMapping
	// Maps cube notation string to the keyboard/mouse input
	InputMap map[string]CubeInput
}

func LoadConfig(path string) CubeInputConfig {

	return CubeInputConfig{}
}

// Write config to json file at ${basePath}/${cfg.Name}.json
func SaveConfig(basePath string, cfg CubeInputConfig) {

}

type CubeInputHandler struct {
	gyroHandler    func(ev ganadapter.GyroEvent)
	moveHandlerMap map[string]func()
}

func NewCubeInputHandler(cfg CubeInputConfig) (*CubeInputHandler, error) {
	moveHandlerMap := make(map[string]func())
	for move, input := range cfg.InputMap {
		handler, err := newMoveHandler(input)
		if err != nil {
			return nil, err
		}

		moveHandlerMap[move] = handler
	}

	gyroHandler := newGyroHandler(cfg.Gyro)

	return &CubeInputHandler{
		moveHandlerMap: moveHandlerMap,
		gyroHandler:    gyroHandler,
	}, nil
}

func newMoveHandler(cfg CubeInput) (func(), error) {
	switch cfg.Type {
	case KEY_TAP:
		return func() {
			robotgo.KeyTap(cfg.Input)
		}, nil
	case KEY_TOGGLE:
		return func() {
			robotgo.KeyToggle(cfg.Input)
		}, nil
	case MOUSE_TAP:
		return func() {
			robotgo.Click(cfg.Input)
		}, nil
	case MOUSE_TOGGLE:
		isDown := false
		return func() {
			if isDown {
				robotgo.MouseUp()
				isDown = false
			} else {
				robotgo.MouseDown()
				isDown = true
			}
		}, nil
	case MOUSE_MOVE:
		return nil, errors.New("Mouse move is not implemented")
	}

	return nil, fmt.Errorf("Unknown type %d", cfg.Type)
}

func newGyroHandler(cfg GyroMapping) func(ev ganadapter.GyroEvent) {
	if cfg.Up == "" && cfg.Down == "" && cfg.Left == "" && cfg.Right == "" {
		// use a noop if gyro config is empty
		return func(ev ganadapter.GyroEvent) {}
	}

	return func(ev ganadapter.GyroEvent) {
		// TODO: Handle gyro events
	}
}

func (h *CubeInputHandler) HandleMoveEvent(ev ganadapter.MoveEvent) {
	handler := h.moveHandlerMap[ev.Name]
	if handler == nil {
		return
	}

	handler()
}

func (h *CubeInputHandler) HandleGyroEvent(ev ganadapter.GyroEvent) {
	if h.gyroHandler == nil {
		return
	}

	h.gyroHandler(ev)
}
