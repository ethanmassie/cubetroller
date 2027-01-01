package ganadapter

import (
	"fmt"

	"tinygo.org/x/bluetooth"
)

var g2_KEY = []byte{0x01, 0x02, 0x42, 0x28, 0x31, 0x91, 0x16, 0x07, 0x20, 0x05, 0x18, 0x54, 0x42, 0x11, 0x12, 0x53}
var g2_IV = []byte{0x11, 0x03, 0x32, 0x28, 0x21, 0x01, 0x76, 0x27, 0x20, 0x95, 0x78, 0x14, 0x32, 0x12, 0x02, 0x43}

const g2_SERVICE_UUID = "6e400001-b5a3-f393-e0a9-e50e24dc4179"
const g2_COMMAND_CHARACTERISTIC_UUID = "28be4a4a-cd67-11e9-a32f-2a2ae2dbcce4"
const g2_STATE_CHARACTERISTIC_UUID = "28be4cb6-cd67-11e9-a32f-2a2ae2dbcce4"
const g2_GYRO_EVENT = 0x01
const g2_MOVE_EVENT = 0x02
const g2_FACELET_EVENT = 0x04
const g2_HARDWARE_EVENT = 0x05
const g2_BATTERY_EVENT = 0x09
const g2_DISCONNECT_EVENT = 0x0D

type GanGen2Driver struct {
	Driver
	lastSerial int
}

func (d *GanGen2Driver) handleGyroEvent(msg *message) {
	if len(msg.bits) < 80 {
		return
	}

	qw := msg.getBitWord(4, 16)
	qx := msg.getBitWord(20, 16)
	qy := msg.getBitWord(36, 16)
	qz := msg.getBitWord(52, 16)
	vx := msg.getBitWord(68, 4)
	vy := msg.getBitWord(72, 4)
	vz := msg.getBitWord(76, 4)

	d.sendGyroEvent(newGyroEvent(qw, qx, qy, qz, vx, vy, vz))
}

func (d *GanGen2Driver) handleMoveEvent(msg *message) {
	if len(msg.bits) < 20 || d.lastSerial == -1 {
		return
	}

	serial := msg.getBitWord(4, 8)
	diff := (serial - d.lastSerial) & 0xff
	if diff == 0 {
		return
	}
	if diff > 7 {
		diff = 7
	}
	d.lastSerial = serial

	// Packets can contain several moves; emit them oldest first.
	for i := diff - 1; i >= 0; i-- {
		offset := 12 + 5*i
		if len(msg.bits) < offset+5 {
			continue
		}

		face := msg.getBitWord(offset, 4)
		direction := msg.getBitWord(offset+4, 1)
		if face < int(UP) || face > int(BACK) {
			continue
		}

		select {
		case d.moveCh <- []MoveEvent{newMoveEvent(Face(face), Direction(direction))}:
		default:
		}
	}
}

func (d *GanGen2Driver) handleHardwareEvent(msg *message) {
	if len(msg.bits) < 105 {
		return
	}

	hwMajor := msg.getBitWord(8, 8)
	hwMinor := msg.getBitWord(16, 8)
	swMajor := msg.getBitWord(24, 8)
	swMinor := msg.getBitWord(32, 8)
	var hardwareName [8]byte
	for i := range hardwareName {
		hardwareName[i] = byte(msg.getBitWord(40+i*8, 8))
	}

	d.sendHardwareEvent(HardwareEvent{
		HardwareName:    string(hardwareName[:]),
		HardwareVersion: fmt.Sprintf("%d.%d", hwMajor, hwMinor),
		SoftwareVersion: fmt.Sprintf("%d.%d", swMajor, swMinor),
		GyroSupported:   msg.getBitWord(104, 1) != 0,
	})
}

func (d *GanGen2Driver) handleBatteryEvent(msg *message) {
	if len(msg.bits) < 16 {
		return
	}
	d.sendBatteryEvent(BatteryEvent{BatteryLevel: msg.getBitWord(8, 8)})
}

func (d *GanGen2Driver) handleState(msg *message) {
	if len(msg.bits) < 4 {
		return
	}

	switch msg.getBitWord(0, 4) {
	case g2_GYRO_EVENT:
		d.handleGyroEvent(msg)
	case g2_MOVE_EVENT:
		d.handleMoveEvent(msg)
	case g2_FACELET_EVENT:
		if len(msg.bits) >= 12 {
			d.lastSerial = msg.getBitWord(4, 8)
		}
	case g2_HARDWARE_EVENT:
		d.handleHardwareEvent(msg)
	case g2_BATTERY_EVENT:
		d.handleBatteryEvent(msg)
	case g2_DISCONNECT_EVENT:
		d.sendDisconnectEvent()
	}
}

func NewGanGen2Driver(device *bluetooth.Device) (IDriver, error) {
	encrypter, err := newSaltedEncrypter(device, g2_KEY, g2_IV)
	if err != nil {
		return nil, err
	}

	driver, err := newDriver(
		device,
		encrypter,
		g2_SERVICE_UUID,
		g2_STATE_CHARACTERISTIC_UUID,
		g2_COMMAND_CHARACTERISTIC_UUID,
	)
	if err != nil {
		return nil, err
	}

	return &GanGen2Driver{Driver: *driver, lastSerial: -1}, nil
}

func (d *GanGen2Driver) MonitorState() error {
	return d.stateCharacteristic.EnableNotifications(func(buf []byte) {
		msg := d.decryptMessage(buf)
		d.handleState(&msg)
	})
}

func (d *GanGen2Driver) SendCubeCommand(command CubeCommand) error {
	msg, err := commandMessage(command, 20, map[CubeCommand][]byte{
		RequestFacelets: {0x04},
		RequestHardware: {0x05},
		RequestBattery:  {0x09},
	}, []byte{
		0x0a, 0x05, 0x39, 0x77, 0x00, 0x00, 0x01, 0x23, 0x45, 0x67,
		0x89, 0xab, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	})
	if err != nil {
		return err
	}
	return d.sendCommandMessage(msg)
}
