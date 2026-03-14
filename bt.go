package main

import (
	"context"
	"fmt"

	"github.com/ethanmassie/cubetroller/internal/device"
	"github.com/ethanmassie/cubetroller/internal/utils"
	"github.com/ethanmassie/cubetroller/pkg/ganadapter"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"tinygo.org/x/bluetooth"
)

type ScanResult struct {
	Name string
	Mac  string
}

type Bt struct {
	ctx      context.Context
	adapter  *bluetooth.Adapter
	stopScan func()
	results  []bluetooth.ScanResult
	cube     ganadapter.IDriver
}

func NewBt() *Bt {
	adapter := bluetooth.DefaultAdapter
	err := adapter.Enable()
	if err != nil {
		panic(err)
	}

	return &Bt{
		adapter: adapter,
		results: []bluetooth.ScanResult{},
	}
}

func (b *Bt) startup(ctx context.Context) {
	b.ctx = ctx
}

func (b *Bt) shutdown(_ context.Context) {
	if b.stopScan != nil {
		b.stopScan()
	}

	if b.cube != nil {
		b.cube.Disconnect()
	}
}

func (b *Bt) watchScan(devsCh chan []bluetooth.ScanResult) {
	for devs := range devsCh {
		b.results = devs
	}
}

func (b *Bt) StartScan() {
	devsCh, stopScan := device.WatchDevices(b.adapter)
	b.stopScan = stopScan

	go b.watchScan(devsCh)
}

func (b *Bt) GetScanResults() []ScanResult {
	return utils.Map(b.results, func(r bluetooth.ScanResult) ScanResult {
		return ScanResult{
			Name: r.LocalName(),
			Mac:  r.Address.String(),
		}
	})
}

func (b *Bt) StopScan() {
	if b.stopScan == nil {
		return
	}

	b.stopScan()
	b.stopScan = nil
	b.results = []bluetooth.ScanResult{}
}

func (b *Bt) Connect(mac string) string {
	actualResult := utils.Find(b.results, func(r bluetooth.ScanResult) bool {
		return r.Address.MAC.String() == mac
	})

	if actualResult == nil {
		return fmt.Sprintf("Unable to locate device with address %s", mac)
	}

	cube, err := device.ConnectCube(b.adapter, actualResult.Address)
	if err != nil {
		return err.Error()
	}

	runtime.EventsEmit(b.ctx, "cube-connected", cube)
	b.cube = cube
	cube.MonitorState()

	go func() {
		for move := range b.cube.GetMoveChan() {
			runtime.EventsEmit(b.ctx, "cube-move", move)
			fmt.Println(move)
		}
	}()

	go func() {
		for gyro := range b.cube.GetGyroChan() {
			runtime.EventsEmit(b.ctx, "cube-gyro", gyro)
		}
	}()

	return ""
}
