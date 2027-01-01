package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/ethanmassie/cubetroller/internal/config"
	"github.com/ethanmassie/cubetroller/internal/cubeinput"
	"github.com/ethanmassie/cubetroller/internal/device"
	"github.com/ethanmassie/cubetroller/pkg/ganadapter"
	"tinygo.org/x/bluetooth"
)

func getDeviceAddr(conf *config.Config) chan bluetooth.Address {
	if conf.Mac != "" {
		return device.FindDevice(bluetooth.DefaultAdapter, device.FindDeviceOptions{Mac: conf.Mac})
	}

	addrChan := make(chan bluetooth.Address, 1)

	go func() {
		defer close(addrChan)

		scanChan, stopScan := device.WatchDevices(bluetooth.DefaultAdapter)
		defer stopScan()

		inputChan := make(chan string, 1)
		go func() {
			scanner := bufio.NewScanner(os.Stdin)
			for scanner.Scan() {
				inputChan <- scanner.Text()
			}
		}()

		var devices []bluetooth.ScanResult

		for {
			select {
			case devices = <-scanChan:
				fmt.Print("\033[H\033[2J") // Clear and redraw the terminal.
				fmt.Println("No MAC address provided, scanning for devices.")
				fmt.Println("(For easier connection add the Mac address to your ~/.config/cubetroller/config.json file)")
				fmt.Println("Nearby devices (enter a number to select):")
				for i, d := range devices {
					name := d.LocalName()
					if name == "" {
						name = "Unknown"
					}
					fmt.Printf("%d) %-24s %s\n", i+1, name, d.Address.MAC)
				}

			case line := <-inputChan:
				n, err := strconv.Atoi(strings.TrimSpace(line))
				if err != nil || n < 1 || n > len(devices) {
					fmt.Println("Enter a valid device number.")
					continue
				}

				addrChan <- devices[n-1].Address
				return
			}
		}
	}()

	return addrChan
}

func initCube(conf *config.Config) ganadapter.IDriver {
	if err := bluetooth.DefaultAdapter.Enable(); err != nil {
		panic(err)
	}

	addr := <-getDeviceAddr(conf)
	cube, err := device.ConnectCube(bluetooth.DefaultAdapter, addr)
	if err != nil {
		panic(err)
	}

	err = cube.SendCubeCommand(ganadapter.RequestReset)
	if err != nil {
		panic(err)
	}

	err = cube.MonitorState()
	if err != nil {
		panic(err)
	}

	fmt.Printf("Cube %s connected\n", addr.String())

	return cube
}

func handleMoves(cube ganadapter.IDriver, inputHandler *cubeinput.CubeInputHandler) {
	for moves := range cube.GetMoveChan() {
		inputHandler.HandleMoveEvents(moves)
	}
}

func handleGyro(cube ganadapter.IDriver, inputHandler *cubeinput.CubeInputHandler) {
	for gyro := range cube.GetGyroChan() {
		inputHandler.HandleGyroEvent(gyro)
	}
}

func main() {
	conf, err := config.GetConfig()
	if err != nil {
		panic(err)
	}

	cube := initCube(conf)
	defer cube.Disconnect()

	// watch sigint and sigterm so we can cleanup the connection
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signalChan)

	inputHandler, err := cubeinput.NewCubeInputHandler(conf.GamepadConfig)
	if err != nil {
		panic(err)
	}

	go handleMoves(cube, inputHandler)
	go handleGyro(cube, inputHandler)

	for {
		select {
		case _ = <-signalChan:
			return
		case <-cube.GetDisconnectChan():
			fmt.Println("Cube disconnected")
			return
		}
	}
}
