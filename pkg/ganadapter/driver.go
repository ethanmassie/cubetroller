package ganadapter

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/ethanmassie/cubetroller/internal/utils"
	"tinygo.org/x/bluetooth"
)

type Face int64

const (
	UP Face = iota
	RIGHT
	FRONT
	DOWN
	LEFT
	BACK
)

var FaceNameMap = map[Face]string{
	UP:    "U",
	RIGHT: "R",
	FRONT: "F",
	DOWN:  "D",
	LEFT:  "L",
	BACK:  "B",
}

type Direction int64

const (
	CLOCKWISE Direction = iota
	COUNTER_CLOCKWISE
)

type MoveEvent struct {
	Face      Face
	Direction Direction
	Name      string
}

func newMoveEvent(face Face, direction Direction) MoveEvent {
	prime := ""
	if direction == COUNTER_CLOCKWISE {
		prime = "'"
	}

	faceName := FaceNameMap[face]

	moveName := faceName + prime

	return MoveEvent{
		Face:      face,
		Direction: direction,
		Name:      moveName,
	}
}

type Quaternion struct {
	W float64
	X float64
	Y float64
	Z float64
}

type Velocity struct {
	X int
	Y int
	Z int
}

type GyroEvent struct {
	Quaternion Quaternion
	Velocity   Velocity
}

func newGyroEvent(qw int, qx int, qy int, qz int, vx int, vy int, vz int) GyroEvent {
	quaternion := Quaternion{
		X: float64((1-(qx>>15)*2)*(qx&0x7FFF)) / 0x7FFF,
		Y: float64((1-(qy>>15)*2)*(qy&0x7FFF)) / 0x7FFF,
		Z: float64((1-(qz>>15)*2)*(qz&0x7FFF)) / 0x7FFF,
		W: float64((1-(qw>>15)*2)*(qw&0x7FFF)) / 0x7FFF,
	}
	velocity := Velocity{
		X: (1 - (vx>>3)*2) * (vx & 0x7),
		Y: (1 - (vy>>3)*2) * (vy & 0x7),
		Z: (1 - (vz>>3)*2) * (vz & 0x7),
	}

	return GyroEvent{
		quaternion,
		velocity,
	}
}

var serviceDriverMap = map[string]func(device *bluetooth.Device) (IDriver, error){
	g2_SERVICE_UUID: NewGanGen2Driver,
	g3_SERVICE_UUID: NewGanGen3Driver,
	g4_SERVICE_UUID: NewGanGen4Driver,
}

type message struct {
	bits string
}

func newMessage(msg []byte) message {
	binaryStrings := utils.Map(msg, func(part byte) string {
		bStr := strconv.FormatInt(int64(part)+0x100, 2)[1:]

		if len(bStr) != 8 {
			fmt.Println("something went wrong with ", part, " ", bStr)
		}

		return bStr
	})

	return message{
		bits: strings.Join(binaryStrings, ""),
	}
}

func (m *message) getBitWord(start int, length int) int {
	bitSlice := m.bits[start : start+length]
	word, err := strconv.ParseInt(bitSlice, 2, 64)
	if err != nil {
		panic(err)
	}

	return int(word)
}

func (m *message) bitsToBytes() []byte {
	if len(m.bits)%8 != 0 {
		return nil
	}
	buf := make([]byte, len(m.bits)/8)
	for i := range buf {
		value, err := strconv.ParseUint(m.bits[i*8:(i+1)*8], 2, 8)
		if err != nil {
			return nil
		}
		buf[i] = byte(value)
	}
	return buf
}

type IDriver interface {
	MonitorState() error
	StopMonitoringState()
	SetMoveEventHandler(callback func(moves []MoveEvent))
	GetMoveChan() chan []MoveEvent
	GetGyroChan() chan GyroEvent
	Disconnect() error
	decryptMessage(cipherText []byte) message
}

type Driver struct {
	IDriver
	moveCh                chan []MoveEvent
	gyroCh                chan GyroEvent
	device                *bluetooth.Device
	encrypter             IEncrypter
	service               *bluetooth.DeviceService
	commandCharacteristic *bluetooth.DeviceCharacteristic
	stateCharacteristic   *bluetooth.DeviceCharacteristic
	moveEventHandler      func(moves []MoveEvent)
}

func (d Driver) Disconnect() error {
	return d.device.Disconnect()
}

func (d Driver) decryptMessage(cipherText []byte) message {
	decryptedMsg := d.encrypter.Decrypt(cipherText)
	return newMessage(decryptedMsg)
}

func (d Driver) StopMonitoringState() {
	d.stateCharacteristic.EnableNotifications(nil)
}

func (d Driver) GetMoveChan() chan []MoveEvent {
	return d.moveCh
}

func (d Driver) GetGyroChan() chan GyroEvent {
	return d.gyroCh
}

func newDriver(
	device *bluetooth.Device,
	encrypter IEncrypter,
	serviceUUID string,
	stateUUID string,
	commandUUID string,
) (*Driver, error) {
	srvcs, err := device.DiscoverServices(nil)
	if err != nil {
		return nil, err
	}

	service := utils.Find(srvcs, func(x bluetooth.DeviceService) bool {
		return x.UUID().String() == serviceUUID
	})

	if service == nil {
		return nil, errors.New("Failed to find the service")
	}

	characteristics, err := service.DiscoverCharacteristics(nil)
	if err != nil {
		return nil, err
	}

	stateCharacteristic := utils.Find(characteristics, func(x bluetooth.DeviceCharacteristic) bool {
		return x.UUID().String() == stateUUID
	})
	if stateCharacteristic == nil {
		return nil, errors.New("Failed to find the state characteristic")
	}

	commandCharacteristic := utils.Find(characteristics, func(x bluetooth.DeviceCharacteristic) bool {
		return x.UUID().String() == commandUUID
	})
	if commandCharacteristic == nil {
		return nil, errors.New("Failed to find the command characteristic")
	}

	moveCh := make(chan []MoveEvent)
	gyroCh := make(chan GyroEvent)

	return &Driver{
		moveCh:                moveCh,
		gyroCh:                gyroCh,
		device:                device,
		encrypter:             encrypter,
		service:               service,
		stateCharacteristic:   stateCharacteristic,
		commandCharacteristic: commandCharacteristic,
	}, nil
}

// Attempt to locate a driver for this device
func FindDriver(device *bluetooth.Device) (IDriver, error) {
	services, err := device.DiscoverServices(nil)
	if err != nil {
		panic(err)
	}

	for _, uuid := range services {
		newDriverFn := serviceDriverMap[uuid.String()]
		if newDriverFn == nil {
			continue
		}

		driver, err := newDriverFn(device)
		if err != nil {
			continue
		}

		return driver, nil
	}

	return nil, errors.New("No compatible driver found")
}

// protocolWord reads a bit field using network bit order, except aligned
// multi-byte fields explicitly requested as little-endian.
func protocolWord(buf []byte, start, width int, littleEndian bool) (int, bool) {
	if start < 0 || width < 1 || width > 32 || start+width > len(buf)*8 {
		return 0, false
	}

	if littleEndian && start%8 == 0 && width%8 == 0 {
		var value uint32
		for i := 0; i < width/8; i++ {
			value |= uint32(buf[start/8+i]) << (8 * i)
		}
		return int(value), true
	}

	var value uint32
	for bit := start; bit < start+width; bit++ {
		value = value<<1 | uint32((buf[bit/8]>>(7-bit%8))&1)
	}
	return int(value), true
}

func newSaltedEncrypter(device *bluetooth.Device, key, iv []byte) (IEncrypter, error) {
	mac := device.Address.MACAddress.Address()
	salt := make([]byte, len(mac))
	for i := range mac {
		salt[i] = mac[len(mac)-1-i]
	}
	return NewGanEncryption(key, iv, salt)
}
