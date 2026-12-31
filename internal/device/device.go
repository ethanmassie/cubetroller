package device

import (
	"fmt"
	"slices"

	"github.com/ethanmassie/cubetroller/pkg/ganadapter"
	"tinygo.org/x/bluetooth"
)

type FindDeviceOptions struct {
	Adapter *bluetooth.Adapter
	Name    string
	Mac     string
}

func FindDevice(adapter *bluetooth.Adapter, opts FindDeviceOptions) chan bluetooth.Address {
	addrCh := make(chan bluetooth.Address)

	go func() {
		err := adapter.Scan(func(a *bluetooth.Adapter, sr bluetooth.ScanResult) {
			fmt.Println(sr)
			macMatch := opts.Mac != "" && sr.Address.MAC.String() == opts.Mac
			nameMatch := opts.Name != "" && sr.LocalName() == opts.Name
			if macMatch || nameMatch {
				adapter.StopScan()
				addrCh <- sr.Address
			}
		})

		if err != nil {
			panic(err)
		}
	}()

	return addrCh
}

type WatchDevicesOptions struct {
	Adapter  *bluetooth.Adapter
	Includes string
}

func WatchDevices(adapter *bluetooth.Adapter) (chan []bluetooth.ScanResult, func()) {
	scanCh := make(chan []bluetooth.ScanResult)

	go func() {
		results := []bluetooth.ScanResult{}
		err := adapter.Scan(func(a *bluetooth.Adapter, sr bluetooth.ScanResult) {
			isRepeat := slices.ContainsFunc(results, func(r bluetooth.ScanResult) bool {
				return r.Address.MAC.Address() == sr.Address.MAC.Address()
			})

			if isRepeat {
				return
			}

			results = append(results, sr)
			snapshot := append([]bluetooth.ScanResult(nil), results...)
			select {
			case scanCh <- snapshot:
			default:
			}
		})

		if err != nil {
			panic(err)
		}
	}()

	stop := func() {
		adapter.StopScan()
	}

	return scanCh, stop
}

func ConnectCube(adapter *bluetooth.Adapter, address bluetooth.Address) (ganadapter.IDriver, error) {
	device, err := adapter.Connect(address, bluetooth.ConnectionParams{})
	if err != nil {
		return nil, err
	}

	driver, err := ganadapter.FindDriver(&device)
	if err != nil {
		return nil, err
	}

	return driver, nil
}
