package ganadapter

import (
	"fmt"
	"slices"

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

func (d GanGen2Driver) handleGyroEvent(msg *message) {
	// Orientation Quaternion
	qw := msg.getBitWord(4, 16)
	qx := msg.getBitWord(20, 16)
	qy := msg.getBitWord(36, 16)
	qz := msg.getBitWord(52, 16)

	// Angular Velocity
	vx := msg.getBitWord(68, 4)
	vy := msg.getBitWord(72, 4)
	vz := msg.getBitWord(76, 4)

	gyroEvent := newGyroEvent(qw, qx, qy, qz, vx, vy, vz)
	select {
	case d.gyroCh <- gyroEvent:
	default:
	}
}

func (d GanGen2Driver) handleMoveEvent(msg *message) {
	serial := msg.getBitWord(4, 8)
	if d.lastSerial == -1 {
		d.lastSerial = serial - 1
	}

	diff := min((serial-d.lastSerial)&0xFF, 7)
	moves := []MoveEvent{}
	for i := diff - 1; i >= 0; i-- {
		offset := 5 * i
		face := Face(msg.getBitWord(12+offset, 4))
		direction := Direction(msg.getBitWord(16+offset, 1))
		moves = append(moves, newMoveEvent(face, direction))
	}

	select {
	case d.moveCh <- moves:
	default:
	}
}

func (d GanGen2Driver) handleState(msg *message) {
	eventType := msg.getBitWord(0, 4)
	switch eventType {
	case g2_GYRO_EVENT:
		d.handleGyroEvent(msg)
	case g2_MOVE_EVENT:
		d.handleMoveEvent(msg)
	case g2_FACELET_EVENT:
		break
	case g2_HARDWARE_EVENT:
		fmt.Println("Hardware Event")
	case g2_BATTERY_EVENT:
		fmt.Println("Battery Event")
	case g2_DISCONNECT_EVENT:
		fmt.Println("Disconnect Event")
	}
}

func NewGanGen2Driver(device *bluetooth.Device) (IDriver, error) {
	mac := device.Address.MACAddress.Address()
	salt := make([]byte, len(mac))
	copy(salt, mac[:])
	slices.Reverse(salt)

	encrypter, err := NewGanEncryption(g2_KEY, g2_IV, salt)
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

	return &GanGen2Driver{
		Driver:     *driver,
		lastSerial: -1,
	}, nil
}

func (d GanGen2Driver) MonitorState() error {
	return d.stateCharacteristic.EnableNotifications(func(buf []byte) {
		msg := d.decryptMessage(buf)
		d.handleState(&msg)
	})
}
