# Cubetroller

Maps moves on a gan smart cube to controller inputs. Thanks to [libvirtualhid](https://github.com/LizardByte/libvirtualhid) we are able to present the
cube as an Xbox 360 controller giving us a highlevel of game support. libvirtualhid also supports keyboard and mouse inputs though I have not implemented that. 

[![Darksouls With Cubetroller](https://github.com/ethanmassie/cubetroller/blob/main/docs/assets/cube-souls-thumbnail.png)](https://github.com/ethanmassie/cubetroller/blob/main/docs/assets/cube-souls.mp4)

## Usage

The cube should be held with green in front. 

### Arguments

CLI arguments override config settings

- `-mac`: mac address of the cube
- `-gamepad-config-file`: path to the gamepad config

### Config

The main config file is at `USER_CONFIG_DIR/cubetroller/config.json` i.e (~/.config/cubetroller/config.json)

config.json
```json
{
    "Mac": "your cube's mac address",
    "GamepadConfigFile": "Default gamepad config file to load (overwrites GamepadConfig)",
    "GamepadConfig": "Inline gamepad configuration"
}
```

gamepad config json
```json
{
    "DefaultPressDuration": "int milliseconds to hold a pressed button",
    "Gyro": {
        "Input": "how to map the gyro (left_stick, right_stick, dpad, or buttons)",
        "Deadzone": "absolute ignored values for gyro (float)",
        "Max": "upper bound of gyro. beyond this value is always 1. (lower = more sensitive)",
        "X": "button to press when possitive x",
        "Y": "button to press when positive y",
        "NegX": "button to press when negative x",
        "NegY": "button to press when negative y"
    },
    "Buttons": [
        {
            "Type": "how to handle the button (press or toggle)",
            "Move": "standard cube notation move (i.e R or R')",
            "Button": "button name in XBOX style",
            "PressDuration": "how long to hold the button (ignored if toggle type)"
        }
    ]
}
```

Gamepad Config Example: 
```json
{
  "DefaultPressDuration": 250,
  "Gyro": {
    "Input": "left_stick",
    "DeadZone": 0.1,
    "Max": 0.4
  },
  "Buttons": [
    {
      "Type": "press",
      "Move": "R",
      "Button": "RB"
    },
    {
      "Type": "press",
      "Move": "R'",
      "Button": "RT"
    },
    {
      "Type": "toggle",
      "Move": "L'",
      "Button": "LB"
    },
    {
      "Type": "press",
      "Move": "L",
      "Button": "LT"
    },
    {
      "Type": "press",
      "Move": "U",
      "Button": "A"
    },
    {
      "Type": "press",
      "Move": "U'",
      "Button": "RS"
    },
    {
      "Type": "press",
      "Move": "D'",
      "Button": "B"
    },
    {
      "Type": "press",
      "Move": "D",
      "Button": "X"
    },
    {
      "Type": "press",
      "Move": "F",
      "Button": "Y"
    },
    {
      "Type": "press",
      "Move": "F'",
      "Button": "RIGHT"
    },
    {
      "Type": "press",
      "Move": "B'",
      "Button": "DOWN"
    },
    {
      "Type": "press",
      "Move": "B",
      "Button": "START"
    }

  ]
}
```

## Limitations

- no keyboard/mouse support (though it is currently possible with steam input config)
- no middle turns
- no auto reconnect

## Development

I have only built this on Linux so windows and mac builds will likely not work. Additionally, the drivers used by libvirtualhid on windows and mac 
require a license. 

### Requirements 
- go >= 1.26
- cmake
- ninja
- task (optional)
- cloned git subomdules 

1. `git clone --recurse-submodules git@github.com:ethanmassie/cubetroller.git`
2. `go get .`
3. use task to either `build` or `run` the project (this will build libvirtualhid and then the go project)

## Thanks and References

- [gan-web-bluetooth](https://github.com/afedotov/gan-web-bluetooth): I referenced this project for implementing the gan protocols and encryption in go. 
- [libvirtualhid](https://github.com/LizardByte/libvirtualhid): This project made the controller support possible.