package ganadapter

import (
	"fmt"

	"tinygo.org/x/bluetooth"
)

var g3_KEY = g2_KEY
var g3_IV = g2_IV

const g3_SERVICE_UUID = "8653000a-43e6-47b7-9cb0-5fc21d4ae340"
const g3_COMMAND_CHARACTERISTIC_UUID = "8653000c-43e6-47b7-9cb0-5fc21d4ae340"
const g3_STATE_CHARACTERISTIC_UUID = "8653000b-43e6-47b7-9cb0-5fc21d4ae340"
const g3_PROTOCOL_MAGIC = 0x55
const g3_MOVE_EVENT = 0x01
const g3_FACELET_EVENT = 0x02
const g3_HARDWARE_EVENT = 0x07
const g3_BATTERY_EVENT = 0x10
const g3_DISCONNECT_EVENT = 0x11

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

func (d *GanGen3Driver) handleMoveEvent(raw []byte) {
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
}

func (d *GanGen3Driver) handleFaceletEvent(raw []byte) {
	serial, ok := protocolWord(raw, 24, 16, true)
	if ok && d.lastSerial == -1 {
		d.lastSerial = serial
	}
}

func (d *GanGen3Driver) handleHardwareEvent(raw []byte) {
	hwMajor, ok1 := protocolWord(raw, 8, 8, false)
	hwMinor, ok2 := protocolWord(raw, 16, 8, false)
	swMajor, ok3 := protocolWord(raw, 24, 8, false)
	swMinor, ok4 := protocolWord(raw, 32, 8, false)
	gyroSupported, ok5 := protocolWord(raw, 104, 1, false)
	if !(ok1 && ok2 && ok3 && ok4 && ok5) || len(raw) < 13 {
		return
	}

	d.sendHardwareEvent(HardwareEvent{
		HardwareName:    string(raw[5:13]),
		HardwareVersion: fmt.Sprintf("%d.%d", hwMajor, hwMinor),
		SoftwareVersion: fmt.Sprintf("%d.%d", swMajor, swMinor),
		GyroSupported:   gyroSupported != 0,
	})
}

func (d *GanGen3Driver) handleBatteryEvent(raw []byte) {
	batteryLevel, ok := protocolWord(raw, 24, 8, false)
	if ok {
		d.sendBatteryEvent(BatteryEvent{BatteryLevel: batteryLevel})
	}
}

func (d *GanGen3Driver) handleState(msg message) {
	raw := []byte(msg.bitsToBytes())
	magic, ok := protocolWord(raw, 0, 8, false)
	if !ok || magic != g3_PROTOCOL_MAGIC {
		return
	}

	eventType, ok := protocolWord(raw, 8, 8, false)
	if !ok {
		return
	}

	switch eventType {
	case g3_MOVE_EVENT:
		d.handleMoveEvent(raw)
	case g3_FACELET_EVENT:
		d.handleFaceletEvent(raw)
	case g3_HARDWARE_EVENT:
		d.handleHardwareEvent(raw)
	case g3_BATTERY_EVENT:
		d.handleBatteryEvent(raw)
	case g3_DISCONNECT_EVENT:
		d.sendDisconnectEvent()
	}
}

func (d *GanGen3Driver) SendCubeCommand(command CubeCommand) error {
	msg, err := commandMessage(command, 16, map[CubeCommand][]byte{
		RequestFacelets: {0x68, 0x01},
		RequestHardware: {0x68, 0x04},
		RequestBattery:  {0x68, 0x07},
	}, []byte{
		0x68, 0x05, 0x05, 0x39, 0x77, 0x00, 0x00, 0x01,
		0x23, 0x45, 0x67, 0x89, 0xab, 0x00, 0x00, 0x00,
	})
	if err != nil {
		return err
	}
	return d.sendCommandMessage(msg)
}
