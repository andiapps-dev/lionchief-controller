// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"errors"
	"testing"
)

type fakeTrainLink struct {
	failWrites int
	failClose  bool
	writes     int
	dials      int
	closes     int
	frames     [][]byte
}

func (f *fakeTrainLink) Write(frame []byte) error {
	f.writes++
	if f.writes <= f.failWrites {
		return errors.New("link lost")
	}
	f.frames = append(f.frames, frame)
	return nil
}

func (f *fakeTrainLink) Close() error {
	f.closes++
	if f.failClose {
		return errors.New("close failed")
	}
	return nil
}

func (f *fakeTrainLink) controller(t *testing.T) *LionchiefController {
	t.Helper()
	lc, err := newController(0, func() (trainLink, error) { f.dials++; return f, nil })
	if err != nil {
		t.Fatal(err)
	}
	return lc
}

func TestBuildFrame(t *testing.T) {
	cases := []struct{ in, want []byte }{
		{[]byte{0x48, 0x01}, []byte{0x00, 0x48, 0x01, 0xb7}},
		{[]byte{0x4c, 0x07}, []byte{0x00, 0x4c, 0x07, 0xad}},
		{[]byte{0x44, 0x01, 0x0f, 0x00}, []byte{0x00, 0x44, 0x01, 0x0f, 0x00, 0xac}},
		{[]byte{0x4d, 0x01, 0x00}, []byte{0x00, 0x4d, 0x01, 0x00, 0xb2}},
		{[]byte{0x80, 0x80}, []byte{0x00, 0x80, 0x80, 0x00}},
	}
	for _, c := range cases {
		if got := buildFrame(c.in); !bytes.Equal(got, c.want) {
			t.Errorf("buildFrame(% x) = % x, want % x", c.in, got, c.want)
		}
	}
}

func TestConnectRetries(t *testing.T) {
	dials := 0
	_, err := newController(0, func() (trainLink, error) { dials++; return nil, errors.New("no train") })
	if err == nil || dials != connectAttempts {
		t.Fatalf("dials=%d err=%v", dials, err)
	}
}

func TestOneConnectionForSeveralCommands(t *testing.T) {
	f := &fakeTrainLink{}
	lc := f.controller(t)
	for range 3 {
		if err := lc.SetHorn(true); err != nil {
			t.Fatal(err)
		}
	}
	lc.Close()
	lc.Close()
	if f.dials != 1 || f.closes != 1 {
		t.Fatalf("dials=%d closes=%d, want 1 and 1", f.dials, f.closes)
	}
}

func TestReconnectsAfterFailedWrite(t *testing.T) {
	f := &fakeTrainLink{failWrites: 2, failClose: true}
	if err := f.controller(t).SetSpeed(12); err != nil {
		t.Fatal(err)
	}
	if f.dials != 3 || f.closes != 2 {
		t.Fatalf("dials=%d closes=%d", f.dials, f.closes)
	}
}

func TestOffCommandsRetryHarder(t *testing.T) {
	stop := map[string]func(*LionchiefController) error{
		"horn off": func(lc *LionchiefController) error { return lc.SetHorn(false) },
		"bell off": func(lc *LionchiefController) error { return lc.SetBell(false) },
		"speed 0":  func(lc *LionchiefController) error { return lc.SetSpeed(0) },
	}
	for name, run := range stop {
		f := &fakeTrainLink{failWrites: offAttempts - 1}
		if err := run(f.controller(t)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	f := &fakeTrainLink{failWrites: writeAttempts}
	if err := f.controller(t).SetHorn(true); err == nil {
		t.Error("horn on should give up")
	}
}

func TestNewControllerRejectsBadMAC(t *testing.T) {
	if _, err := NewLionchiefController("nope"); err == nil {
		t.Fatal("want error")
	}
}

func TestNewLionchiefControllerConnects(t *testing.T) {
	real := dialerFor
	t.Cleanup(func() { dialerFor = real })

	f := &fakeTrainLink{}
	dialerFor = func([6]uint8) func() (trainLink, error) {
		return func() (trainLink, error) { return f, nil }
	}
	lc, err := NewLionchiefController("AA:BB:CC:DD:EE:FF")
	if err != nil {
		t.Fatal(err)
	}
	lc.Close()
	if f.closes != 1 {
		t.Fatalf("closes=%d", f.closes)
	}
}
