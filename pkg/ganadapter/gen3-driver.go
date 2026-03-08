package ganadapter

import (
	"errors"

	"tinygo.org/x/bluetooth"
)

var g3_KEY = g2_KEY
var g3_IV = g2_IV

const g3_SERVICE_UUID = "8653000a-43e6-47b7-9cb0-5fc21d4ae340"
const g3_COMMAND_CHARACTERISTIC_UUID = "8653000c-43e6-47b7-9cb0-5fc21d4ae340"
const g3_STATE_CHARACTERISTIC_UUID = "8653000b-43e6-47b7-9cb0-5fc21d4ae340"

type GanGen3Driver struct {
	Driver
}

func NewGanGen3Driver(device *bluetooth.Device) (IDriver, error) {
	return nil, errors.New("Gen 3 driver not implemented")
}
