package config

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
)

type GyroInput string

const (
	GyroLeftStick  GyroInput = "left_stick"
	GyroRightStick GyroInput = "right_stick"
	GyroDPAD       GyroInput = "dpad"
	GyroButtons    GyroInput = "buttons"
)

type ButtonType string

const (
	ButtonPress  ButtonType = "press"
	ButtonToggle ButtonType = "toggle"
)

type Config struct {
	// mac address of the cube. when specified used to find the device
	Mac string
	// path to the gamepad config file. overwrites GamepadConfig if present
	GamepadConfigFile string
	// inline gamepad config
	GamepadConfig GamepadConfig
}

type GamepadConfig struct {
	// configuration for the gyro mapping
	Gyro GyroConfig
	// how long to hold a press button if no duration is specified
	DefaultPressDuration int
	// list of buttons to press
	Buttons []ButtonConfig
}

type GyroConfig struct {
	// which controller input type to drive with gyro (left_stick, right-stick, dpad, or buttons)
	Input GyroInput
	// cube rotation values to ignore. this is basically mandatory since the cube will never perfectly sit at 0
	Deadzone float32
	// max cube rotation value (lower = more sensitive)
	Max float32
	// button to press for positive x
	X string
	// button to press for positive y
	Y string
	// button to press for negative x
	NegX string
	// button to press for negative y
	NegY string
}

type ButtonConfig struct {
	// button behavior: press or toggle
	Type ButtonType
	// cube move in standard notation
	Move string
	// controller button to press
	Button string
	// how long to hold this button if it is a press
	PressDuration int
}

const CONFIG_PATH = "cubetroller/config.json"

func parseArgs(conf *Config) {
	mac := flag.String("mac", "", "mac address of the cube")
	gamepadConfigFile := flag.String("gamepad-config-file", "", "path to the gamepad config file")
	flag.Parse()

	if *mac != "" {
		conf.Mac = *mac
	}

	if *gamepadConfigFile != "" {
		conf.GamepadConfigFile = *gamepadConfigFile
	}
}

func getConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s/%s", configDir, CONFIG_PATH), nil
}

func readConfigFile() (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return nil, err
	}
	var conf = Config{}
	if _, err := os.Stat(configPath); errors.Is(err, os.ErrNotExist) {
		return &conf, nil
	}

	content, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(content, &conf)

	if err != nil {
		return nil, err
	}

	return &conf, nil
}

func getGamepadConfig(conf *Config) (*GamepadConfig, error) {
	if conf.GamepadConfigFile != "" {
		gamepadConfig := GamepadConfig{}
		content, err := os.ReadFile(conf.GamepadConfigFile)
		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(content, &gamepadConfig)

		if err != nil {
			return nil, err
		}

		return &gamepadConfig, nil
	}

	return &conf.GamepadConfig, nil
}

func GetConfig() (*Config, error) {
	conf, err := readConfigFile()
	if err != nil {
		return nil, err
	}

	parseArgs(conf)
	gamepadConfig, err := getGamepadConfig(conf)
	if err != nil {
		return nil, err
	}
	conf.GamepadConfig = *gamepadConfig

	return conf, nil
}
