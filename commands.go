// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"math"
	"time"
)

// step is one validated command, ready to run against a connected train.
type step func(*LionchiefController) error

const maxSleepSeconds = 300

var boolCommands = map[string]func(*LionchiefController, bool) error{
	"horn":    (*LionchiefController).SetHorn,
	"bell":    (*LionchiefController).SetBell,
	"reverse": (*LionchiefController).SetReverse,
}

var intCommands = map[string]struct {
	max int
	run func(*LionchiefController, int) error
}{
	"speed":         {31, (*LionchiefController).SetSpeed},
	"speak":         {255, (*LionchiefController).SetSpeak},
	"over_volume":   {7, (*LionchiefController).SetOverVolume},
	"horn_volume":   {15, (*LionchiefController).SetHornVolume},
	"bell_volume":   {15, (*LionchiefController).SetBellVolume},
	"speech_volume": {15, (*LionchiefController).SetSpeechVolume},
	"engine_volume": {15, (*LionchiefController).SetEngineVolume},
	"bell_pitch":    {4, (*LionchiefController).SetBellPitch},
	"horn_pitch":    {4, (*LionchiefController).SetHornPitch},
}

// compile turns the request's command list into steps, rejecting unknown
// names, wrong types and out-of-range values.
func compile(commands []map[string]any) ([]step, error) {
	steps := make([]step, 0, len(commands))
	for i, command := range commands {
		if len(command) != 1 {
			return nil, fmt.Errorf("command %d: want exactly one key, got %d", i+1, len(command))
		}
		for name, value := range command {
			s, err := compileOne(name, value)
			if err != nil {
				return nil, fmt.Errorf("command %d: %w", i+1, err)
			}
			steps = append(steps, s)
		}
	}
	return steps, nil
}

func compileOne(name string, value any) (step, error) {
	if run, ok := boolCommands[name]; ok {
		on, ok := value.(bool)
		if !ok {
			return nil, fmt.Errorf("%s needs true or false", name)
		}
		return func(lc *LionchiefController) error { return run(lc, on) }, nil
	}

	number, isNumber := value.(float64)
	if name == "sleep" {
		if !isNumber || number < 0 || number > maxSleepSeconds {
			return nil, fmt.Errorf("sleep needs a number of seconds from 0 to %d", maxSleepSeconds)
		}
		return func(*LionchiefController) error {
			time.Sleep(time.Duration(number * float64(time.Second)))
			return nil
		}, nil
	}

	command, ok := intCommands[name]
	if !ok {
		return nil, fmt.Errorf("unknown command: %s", name)
	}
	if !isNumber || number != math.Trunc(number) || number < 0 || number > float64(command.max) {
		return nil, fmt.Errorf("%s needs a whole number from 0 to %d", name, command.max)
	}
	return func(lc *LionchiefController) error { return command.run(lc, int(number)) }, nil
}
