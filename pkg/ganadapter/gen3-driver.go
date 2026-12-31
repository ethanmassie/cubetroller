package ganadapter

import (
	"tinygo.org/x/bluetooth"
)

var g3_KEY = g2_KEY
var g3_IV = g2_IV

const g3_SERVICE_UUID = "8653000a-43e6-47b7-9cb0-5fc21d4ae340"
const g3_COMMAND_CHARACTERISTIC_UUID = "8653000c-43e6-47b7-9cb0-5fc21d4ae340"
const g3_STATE_CHARACTERISTIC_UUID = "8653000b-43e6-47b7-9cb0-5fc21d4ae340"

type GanGen3Driver struct {
	Driver
	lastSerial int
}

func NewGanGen3Driver(device *bluetooth.Device) (IDriver, error) {
	encrypter, err := newSaltedEncrypter(device, g3_KEY, g3_IV)
	if err != nil {
		return nil, err
	}

	driver, err := newDriver(
		device, encrypter, g3_SERVICE_UUID,
		g3_STATE_CHARACTERISTIC_UUID, g3_COMMAND_CHARACTERISTIC_UUID,
	)
	if err != nil {
		return nil, err
	}

	return &GanGen3Driver{Driver: *driver, lastSerial: -1}, nil
}

func (d *GanGen3Driver) MonitorState() error {
	return d.stateCharacteristic.EnableNotifications(func(buf []byte) {
		msg := d.decryptMessage(buf)
		d.handleState(msg)
	})
}

func (d *GanGen3Driver) handleState(msg message) {
	raw := []byte(msg.bitsToBytes())
	magic, ok := protocolWord(raw, 0, 8, false)
	if !ok || magic != 0x55 {
		return
	}

	eventType, ok := protocolWord(raw, 8, 8, false)
	if !ok {
		return
	}

	switch eventType {
	case 0x01: // MOVE
		serial, ok := protocolWord(raw, 56, 16, true)
		if !ok {
			return
		}
		if d.lastSerial == -1 || serial == d.lastSerial {
			return
		}

		direction, ok := protocolWord(raw, 72, 2, false)
		if !ok || direction > 1 {
			return
		}
		faceCode, ok := protocolWord(raw, 74, 6, false)
		if !ok {
			return
		}
		face := []int{2, 32, 8, 1, 16, 4}
		faceIndex := -1
		for i, code := range face {
			if code == faceCode {
				faceIndex = i
				break
			}
		}
		if faceIndex < 0 {
			return
		}

		d.lastSerial = serial
		select {
		case d.moveCh <- []MoveEvent{newMoveEvent(Face(faceIndex), Direction(direction))}:
		default:
		}

	case 0x02: // FACELETS: establish the initial move serial
		serial, ok := protocolWord(raw, 24, 16, true)
		if ok && d.lastSerial == -1 {
			d.lastSerial = serial
		}
	}
}
