// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func decode(t *testing.T, raw string) []map[string]any {
	t.Helper()
	var commands []map[string]any
	if err := json.Unmarshal([]byte(raw), &commands); err != nil {
		t.Fatal(err)
	}
	return commands
}

func TestEveryCommandWritesItsFrame(t *testing.T) {
	cases := []struct {
		command string
		want    []byte // command bytes, without header and checksum
	}{
		{`{"horn":true}`, []byte{0x48, 1}},
		{`{"horn":false}`, []byte{0x48, 0}},
		{`{"bell":true}`, []byte{0x47, 1}},
		{`{"reverse":true}`, []byte{0x46, 2}},
		{`{"reverse":false}`, []byte{0x46, 1}},
		{`{"speed":12}`, []byte{0x45, 12}},
		{`{"speak":1}`, []byte{0x4d, 1, 0}},
		{`{"over_volume":7}`, []byte{0x4c, 7}},
		{`{"horn_volume":15}`, []byte{0x44, 1, 15, 0}},
		{`{"bell_volume":2}`, []byte{0x44, 2, 2, 0}},
		{`{"speech_volume":3}`, []byte{0x44, 3, 3, 0}},
		{`{"engine_volume":4}`, []byte{0x44, 4, 4, 0}},
		{`{"horn_pitch":0}`, []byte{0x44, 1, 0x0e, 0xfe}},
		{`{"bell_pitch":4}`, []byte{0x44, 2, 0x0e, 2}},
	}
	for _, c := range cases {
		steps, err := compile(decode(t, "["+c.command+"]"))
		if err != nil {
			t.Fatalf("%s: %v", c.command, err)
		}
		f := &fakeTrainLink{}
		if err := steps[0](f.controller(t)); err != nil {
			t.Fatalf("%s: %v", c.command, err)
		}
		if want := buildFrame(c.want); len(f.frames) != 1 || !bytes.Equal(f.frames[0], want) {
			t.Errorf("%s wrote % x, want % x", c.command, f.frames, want)
		}
	}
}

func TestSleep(t *testing.T) {
	steps, err := compile(decode(t, `[{"sleep":0.001}]`))
	if err != nil {
		t.Fatal(err)
	}
	if err := steps[0](nil); err != nil {
		t.Fatal(err)
	}
}

func TestCompileRejects(t *testing.T) {
	for _, raw := range []string{
		`[{"fly":true}]`, `[{}]`, `[{"horn":true,"bell":true}]`, `[{"horn":1}]`,
		`[{"speed":32}]`, `[{"speed":-1}]`, `[{"speed":1.5}]`, `[{"speed":true}]`,
		`[{"over_volume":8}]`, `[{"sleep":-1}]`, `[{"sleep":301}]`, `[{"sleep":"1"}]`,
	} {
		if _, err := compile(decode(t, raw)); err == nil {
			t.Errorf("%s accepted", raw)
		}
	}
}
