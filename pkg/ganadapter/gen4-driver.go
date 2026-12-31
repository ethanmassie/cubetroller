package ganadapter

import (
	"tinygo.org/x/bluetooth"
)

var g4_KEY = g2_KEY
var g4_IV = g2_IV

const g4_SERVICE_UUID = "00000010-0000-fff7-fff6-fff5fff4fff0"
const g4_COMMAND_CHARACTERISTIC_UUID = "0000fff5-0000-1000-8000-00805f9b34fb"
const g4_STATE_CHARACTERISTIC_UUID = "0000fff6-0000-1000-8000-00805f9b34fb"

type GanGen4Driver struct {
	Driver
	lastSerial int
}

func NewGanGen4Driver(device *bluetooth.Device) (IDriver, error) {
	encrypter, err := newSaltedEncrypter(device, g4_KEY, g4_IV)
	if err != nil {
		return nil, err
	}

	driver, err := newDriver(
		device, encrypter, g4_SERVICE_UUID,
		g4_STATE_CHARACTERISTIC_UUID, g4_COMMAND_CHARACTERISTIC_UUID,
	)
	if err != nil {
		return nil, err
	}

	return &GanGen4Driver{Driver: *driver, lastSerial: -1}, nil
}

func (d *GanGen4Driver) MonitorState() error {
	return d.stateCharacteristic.EnableNotifications(func(buf []byte) {
		msg := d.decryptMessage(buf)
		d.handleState(msg)
	})
}

func (d *GanGen4Driver) handleState(msg message) {
	raw := []byte(msg.bitsToBytes())
	eventType, ok := protocolWord(raw, 0, 8, false)
	if !ok {
		return
	}

	switch eventType {
	case 0x01: // MOVE
		serial, ok := protocolWord(raw, 48, 16, true)
		if !ok || d.lastSerial == -1 || serial == d.lastSerial {
			return
		}

		direction, ok := protocolWord(raw, 64, 2, false)
		if !ok || direction > 1 {
			return
		}
		faceCode, ok := protocolWord(raw, 66, 6, false)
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

	case 0xed: // FACELETS: establish the initial move serial
		serial, ok := protocolWord(raw, 16, 16, true)
		if ok && d.lastSerial == -1 {
			d.lastSerial = serial
		}

	case 0xec: // GYRO
		qw, ok1 := protocolWord(raw, 16, 16, false)
		qx, ok2 := protocolWord(raw, 32, 16, false)
		qy, ok3 := protocolWord(raw, 48, 16, false)
		qz, ok4 := protocolWord(raw, 64, 16, false)
		vx, ok5 := protocolWord(raw, 80, 4, false)
		vy, ok6 := protocolWord(raw, 84, 4, false)
		vz, ok7 := protocolWord(raw, 88, 4, false)
		if !(ok1 && ok2 && ok3 && ok4 && ok5 && ok6 && ok7) {
			return
		}

		select {
		case d.gyroCh <- newGyroEvent(qw, qx, qy, qz, vx, vy, vz):
		default:
		}
	}
}
