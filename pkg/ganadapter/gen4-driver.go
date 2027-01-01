package ganadapter

import (
	"fmt"
	"strings"

	"tinygo.org/x/bluetooth"
)

var g4_KEY = g2_KEY
var g4_IV = g2_IV

const g4_SERVICE_UUID = "00000010-0000-fff7-fff6-fff5fff4fff0"
const g4_COMMAND_CHARACTERISTIC_UUID = "0000fff5-0000-1000-8000-00805f9b34fb"
const g4_STATE_CHARACTERISTIC_UUID = "0000fff6-0000-1000-8000-00805f9b34fb"
const g4_MOVE_EVENT = 0x01
const g4_GYRO_EVENT = 0xec
const g4_FACELET_EVENT = 0xed
const g4_BATTERY_EVENT = 0xef
const g4_DISCONNECT_EVENT = 0xea
const g4_PRODUCT_DATE_EVENT = 0xfa
const g4_HARDWARE_NAME_EVENT = 0xfc
const g4_SOFTWARE_VERSION_EVENT = 0xfd
const g4_HARDWARE_VERSION_EVENT = 0xfe

type GanGen4Driver struct {
	Driver
	lastSerial   int
	hardwareInfo map[int]string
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

	return &GanGen4Driver{Driver: *driver, lastSerial: -1, hardwareInfo: make(map[int]string)}, nil
}

func (d *GanGen4Driver) MonitorState() error {
	return d.stateCharacteristic.EnableNotifications(func(buf []byte) {
		msg := d.decryptMessage(buf)
		d.handleState(msg)
	})
}

func (d *GanGen4Driver) handleMoveEvent(raw []byte) {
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
}

func (d *GanGen4Driver) handleFaceletEvent(raw []byte) {
	serial, ok := protocolWord(raw, 16, 16, true)
	if ok && d.lastSerial == -1 {
		d.lastSerial = serial
	}
}

func (d *GanGen4Driver) handleGyroEvent(raw []byte) {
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

	d.sendGyroEvent(newGyroEvent(qw, qx, qy, qz, vx, vy, vz))
}

func (d *GanGen4Driver) handleHardwareEvent(raw []byte, eventType int) {
	dataLength, ok := protocolWord(raw, 8, 8, false)
	if !ok || dataLength < 1 {
		return
	}
	if d.hardwareInfo == nil {
		d.hardwareInfo = make(map[int]string)
	}

	switch eventType {
	case g4_PRODUCT_DATE_EVENT:
		year, ok1 := protocolWord(raw, 24, 16, true)
		month, ok2 := protocolWord(raw, 40, 8, false)
		day, ok3 := protocolWord(raw, 48, 8, false)
		if ok1 && ok2 && ok3 {
			d.hardwareInfo[eventType] = fmt.Sprintf("%04d-%02d-%02d", year, month, day)
		}
	case g4_HARDWARE_NAME_EVENT:
		var name strings.Builder
		for i := 0; i < dataLength-1; i++ {
			value, ok := protocolWord(raw, 24+i*8, 8, false)
			if !ok {
				return
			}
			name.WriteByte(byte(value))
		}
		d.hardwareInfo[eventType] = name.String()
	case g4_SOFTWARE_VERSION_EVENT, g4_HARDWARE_VERSION_EVENT:
		major, ok1 := protocolWord(raw, 24, 4, false)
		minor, ok2 := protocolWord(raw, 28, 4, false)
		if ok1 && ok2 {
			d.hardwareInfo[eventType] = fmt.Sprintf("%d.%d", major, minor)
		}
	}

	if len(d.hardwareInfo) == 4 {
		d.sendHardwareEvent(HardwareEvent{
			HardwareName:    d.hardwareInfo[g4_HARDWARE_NAME_EVENT],
			HardwareVersion: d.hardwareInfo[g4_HARDWARE_VERSION_EVENT],
			SoftwareVersion: d.hardwareInfo[g4_SOFTWARE_VERSION_EVENT],
			ProductDate:     d.hardwareInfo[g4_PRODUCT_DATE_EVENT],
			GyroSupported:   d.hardwareInfo[g4_HARDWARE_NAME_EVENT] == "GAN12uiM",
		})
	}
}

func (d *GanGen4Driver) handleBatteryEvent(raw []byte) {
	dataLength, ok := protocolWord(raw, 8, 8, false)
	if !ok {
		return
	}
	batteryLevel, ok := protocolWord(raw, 8+dataLength*8, 8, false)
	if ok {
		d.sendBatteryEvent(BatteryEvent{BatteryLevel: batteryLevel})
	}
}

func (d *GanGen4Driver) handleState(msg message) {
	raw := []byte(msg.bitsToBytes())
	eventType, ok := protocolWord(raw, 0, 8, false)
	if !ok {
		return
	}

	switch eventType {
	case g4_MOVE_EVENT:
		d.handleMoveEvent(raw)
	case g4_FACELET_EVENT:
		d.handleFaceletEvent(raw)
	case g4_GYRO_EVENT:
		d.handleGyroEvent(raw)
	case g4_PRODUCT_DATE_EVENT, g4_HARDWARE_NAME_EVENT, g4_SOFTWARE_VERSION_EVENT, g4_HARDWARE_VERSION_EVENT:
		d.handleHardwareEvent(raw, eventType)
	case g4_BATTERY_EVENT:
		d.handleBatteryEvent(raw)
	case g4_DISCONNECT_EVENT:
		d.sendDisconnectEvent()
	}
}

func (d *GanGen4Driver) SendCubeCommand(command CubeCommand) error {
	msg, err := commandMessage(command, 20, map[CubeCommand][]byte{
		RequestFacelets: {0xdd, 0x04, 0x00, 0xed, 0x00, 0x00},
		RequestHardware: {0xdf, 0x03, 0x00, 0x00, 0x00},
		RequestBattery:  {0xdd, 0x04, 0x00, 0xef, 0x00, 0x00},
	}, []byte{
		0xd2, 0x0d, 0x05, 0x39, 0x77, 0x00, 0x00, 0x01,
		0x23, 0x45, 0x67, 0x89, 0xab, 0x00, 0x00, 0x00,
	})
	if err != nil {
		return err
	}
	return d.sendCommandMessage(msg)
}
