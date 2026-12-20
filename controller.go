// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"log/slog"
	"time"
)

const (
	connectAttempts = 4
	connectTimeout  = 8 * time.Second
	writeTimeout    = 3 * time.Second

	writeAttempts = 3
	// offAttempts is for commands that stop something (horn off, bell off,
	// speed 0), where giving up leaves the train noisy or moving.
	offAttempts = 8
)

// trainLink is an open connection to a train.
type trainLink interface {
	Write(frame []byte) error
	Close() error
}

// LionchiefController holds one Bluetooth connection to a train for the
// duration of a request, reconnecting if it drops.
type LionchiefController struct {
	dial       func() (trainLink, error)
	link       trainLink
	retryDelay time.Duration
}

// dialerFor is replaced in tests, which have no Bluetooth adapter.
var dialerFor = trainDialer

// NewLionchiefController connects to the train with the given MAC address.
func NewLionchiefController(macAddress string) (*LionchiefController, error) {
	mac, err := parseMAC(macAddress)
	if err != nil {
		return nil, err
	}

	return newController(time.Second, dialerFor(mac))
}

func newController(retryDelay time.Duration, dial func() (trainLink, error)) (*LionchiefController, error) {
	lc := &LionchiefController{dial: dial, retryDelay: retryDelay}

	var err error
	for attempt := 1; attempt <= connectAttempts; attempt++ {
		if lc.link, err = lc.dial(); err == nil {
			return lc, nil
		}
		slog.Warn("Connection attempt failed", "attempt", attempt, "max", connectAttempts, "error", err)
		if attempt < connectAttempts {
			time.Sleep(lc.retryDelay)
		}
	}
	return nil, fmt.Errorf("no connection after %d attempts: %w", connectAttempts, err)
}

// drop discards the current connection so the next attempt dials afresh.
func (lc *LionchiefController) drop() {
	if lc.link == nil {
		return
	}
	if err := lc.link.Close(); err != nil {
		slog.Warn("Closing connection failed (ignored)", "error", err)
	}
	lc.link = nil
}

// buildFrame wraps a command in the train's wire format: a leading 0x00,
// the command bytes, and a trailing checksum so the byte sum is 0 mod 256.
func buildFrame(values []byte) []byte {
	sum := 0
	for _, v := range values {
		sum += int(v)
	}
	frame := make([]byte, len(values)+2)
	copy(frame[1:], values)
	frame[len(frame)-1] = byte((256 - sum%256) % 256)
	return frame
}

// send writes one command, redialing and retrying: these trains have a
// flaky BLE stack.
func (lc *LionchiefController) send(attempts int, values ...byte) error {
	frame := buildFrame(values)

	var err error
	for attempt := 1; attempt <= attempts; attempt++ {
		if lc.link == nil {
			lc.link, err = lc.dial()
		}
		if lc.link != nil {
			if err = lc.link.Write(frame); err == nil {
				slog.Info("Sent", "frame", fmt.Sprintf("%x", frame), "attempt", attempt)
				return nil
			}
			// A failed write leaves the link in an unknown state.
			lc.drop()
		}
		slog.Warn("Send failed", "frame", fmt.Sprintf("%x", frame), "attempt", attempt, "max", attempts, "error", err)
		if attempt < attempts {
			time.Sleep(lc.retryDelay)
		}
	}
	return err
}

func (lc *LionchiefController) toggle(command byte, on bool) error {
	if on {
		return lc.send(writeAttempts, command, 1)
	}
	return lc.send(offAttempts, command, 0)
}

func (lc *LionchiefController) SetHorn(on bool) error { return lc.toggle(0x48, on) }

func (lc *LionchiefController) SetBell(on bool) error { return lc.toggle(0x47, on) }

// SetSpeed sets the throttle, 0 (stop) to 31.
func (lc *LionchiefController) SetSpeed(speed int) error {
	if speed == 0 {
		return lc.send(offAttempts, 0x45, 0)
	}
	return lc.send(writeAttempts, 0x45, byte(speed))
}

// SetSpeak plays a speech phrase; 0 picks one at random.
func (lc *LionchiefController) SetSpeak(phrase int) error {
	return lc.send(writeAttempts, 0x4d, byte(phrase), 0)
}

func (lc *LionchiefController) SetReverse(on bool) error {
	direction := byte(0x01)
	if on {
		direction = 0x02
	}
	return lc.send(writeAttempts, 0x46, direction)
}

// SetOverVolume sets the master volume, 0 to 7. Upstream notes call 0x4c
// the steam chuff volume, but on the train this was tested with it is what
// makes horn, bell and speech loud.
func (lc *LionchiefController) SetOverVolume(volume int) error {
	return lc.send(writeAttempts, 0x4c, byte(volume))
}

// setChannelVolume sets one sound's volume, 0 to 15. The fourth byte is the
// pitch (0 = neutral); the train ignores the command without it.
func (lc *LionchiefController) setChannelVolume(sound byte, volume int) error {
	return lc.send(writeAttempts, 0x44, sound, byte(volume), 0)
}

func (lc *LionchiefController) SetHornVolume(v int) error   { return lc.setChannelVolume(0x01, v) }
func (lc *LionchiefController) SetBellVolume(v int) error   { return lc.setChannelVolume(0x02, v) }
func (lc *LionchiefController) SetSpeechVolume(v int) error { return lc.setChannelVolume(0x03, v) }
func (lc *LionchiefController) SetEngineVolume(v int) error { return lc.setChannelVolume(0x04, v) }

// setPitch takes a level from 0 to 4; on the wire it is -2 to 2.
func (lc *LionchiefController) setPitch(sound byte, level int) error {
	return lc.send(writeAttempts, 0x44, sound, 0x0e, byte(int8(level-2)))
}

func (lc *LionchiefController) SetHornPitch(level int) error { return lc.setPitch(0x01, level) }
func (lc *LionchiefController) SetBellPitch(level int) error { return lc.setPitch(0x02, level) }

// Close disconnects from the train.
func (lc *LionchiefController) Close() { lc.drop() }
