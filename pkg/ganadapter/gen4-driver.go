package ganadapter

import (
	"errors"

	"tinygo.org/x/bluetooth"
)

var g4_KEY = g2_KEY
var g4_IV = g2_IV

const g4_SERVICE_UUID = "00000010-0000-fff7-fff6-fff5fff4fff0"
const g4_COMMAND_CHARACTERISTIC_UUID = "0000fff5-0000-1000-8000-00805f9b34fb"
const g4_STATE_CHARACTERISTIC_UUID = "0000fff6-0000-1000-8000-00805f9b34fb"

type GanGen4Driver struct {
	Driver
}

func NewGanGen4Driver(device *bluetooth.Device) (IDriver, error) {
	return nil, errors.New("Gen 4 driver not implemented")
}
