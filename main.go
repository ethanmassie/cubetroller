package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/ethanmassie/cubetroller/internal/config"
	"github.com/ethanmassie/cubetroller/internal/device"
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
				fmt.Println("Nearby devices (enter a number to select):")
				for i, d := range devices {
					fmt.Printf("%d) %-24s %s\n", i+1, d.LocalName(), d.Address.MAC)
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

func main() {
	conf, err := config.GetConfig()
	if err != nil {
		panic(err)
	}

	if err := bluetooth.DefaultAdapter.Enable(); err != nil {
		panic(err)
	}

	addr := <-getDeviceAddr(conf)
	cube, err := device.ConnectCube(bluetooth.DefaultAdapter, addr)
	if err != nil {
		panic(err)
	}
	defer cube.Disconnect()

	err = cube.MonitorState()
	if err != nil {
		panic(err)
	}

	for move := range cube.GetMoveChan() {
		fmt.Println(move)
	}

	select {}
}
