// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// fakeTrain returns an attConn wired to a local socket pair, and the other
// end's fd standing in for the train. SEQPACKET keeps PDU boundaries, as the
// real L2CAP socket does.
func fakeTrain(t *testing.T) (*attConn, int) {
	t.Helper()
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_SEQPACKET, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { unix.Close(fds[0]); unix.Close(fds[1]) })
	return &attConn{fd: fds[0], timeout: 200 * time.Millisecond}, fds[1]
}

func queue(t *testing.T, fd int, pdus ...[]byte) {
	t.Helper()
	for _, p := range pdus {
		if _, err := unix.Write(fd, p); err != nil {
			t.Fatal(err)
		}
	}
}

func expect(t *testing.T, fd int, want []byte) {
	t.Helper()
	buf := make([]byte, 64)
	n, err := unix.Read(fd, buf)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf[:n], want) {
		t.Errorf("train received % x, want % x", buf[:n], want)
	}
}

func TestATTWrite(t *testing.T) {
	c, train := fakeTrain(t)
	queue(t, train, []byte{opWriteResponse})
	if err := c.Write([]byte{0x00, 0x48, 0x01, 0xb7}); err != nil {
		t.Fatal(err)
	}
	expect(t, train, []byte{0x12, 0x25, 0x00, 0x00, 0x48, 0x01, 0xb7})
}

func TestATTWriteRejected(t *testing.T) {
	c, train := fakeTrain(t)
	queue(t, train, []byte{opErrorResponse, opWriteRequest, 0x25, 0x00, 0x03})
	if err := c.Write([]byte{1}); err == nil {
		t.Fatal("want error for ATT error response")
	}
}

func TestATTWriteTimesOut(t *testing.T) {
	c, _ := fakeTrain(t)
	if err := c.Write([]byte{1}); !errors.Is(err, unix.ETIMEDOUT) {
		t.Fatalf("got %v, want timeout", err)
	}
}

func TestATTAnswersTrainWhileWaiting(t *testing.T) {
	c, train := fakeTrain(t)
	queue(t, train,
		[]byte{opExchangeMTURequest, 0x40, 0x00},
		[]byte{opNotification, 0x26, 0x00, 0x01},
		[]byte{opIndication, 0x26, 0x00, 0x01},
		[]byte{0x10, 0x01, 0x00, 0xff, 0xff, 0x00, 0x28}, // discovery request
		[]byte{opWriteResponse})
	if err := c.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	expect(t, train, []byte{0x12, 0x25, 0x00, 1})
	expect(t, train, []byte{opExchangeMTUReply, 23, 0})
	expect(t, train, []byte{opConfirmation})
	expect(t, train, []byte{opErrorResponse, 0x10, 0, 0, attErrNotSupported})
}

func TestParseMAC(t *testing.T) {
	got, err := parseMAC("AA:BB:CC:01:d4:fb")
	if err != nil || got != [6]uint8{0xaa, 0xbb, 0xcc, 0x01, 0xd4, 0xfb} {
		t.Fatalf("got % x, %v", got, err)
	}
	for _, bad := range []string{"", "AA:BB:CC:DD:EE", "AA:BB:CC:DD:EE:ZZ", "AABBCCDDEEFF", "A:BB:CC:DD:EE:FF"} {
		if _, err := parseMAC(bad); err == nil {
			t.Errorf("parseMAC(%q) accepted", bad)
		}
	}
}

func TestATTErrorPaths(t *testing.T) {
	// An error response about some other request is not our write failing.
	c, train := fakeTrain(t)
	queue(t, train, []byte{opErrorResponse, 0x0a, 0x01, 0x00, 0x01}, []byte{opWriteResponse})
	if err := c.Write([]byte{1}); err != nil {
		t.Errorf("unrelated error response: %v", err)
	}

	// The train hangs up while we wait.
	c, train = fakeTrain(t)
	if err := unix.Shutdown(train, unix.SHUT_WR); err != nil {
		t.Fatal(err)
	}
	if err := c.Write([]byte{1}); err == nil {
		t.Error("want error when the train disconnects")
	}

	// Writing on a closed connection.
	c, _ = fakeTrain(t)
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if err := c.Write([]byte{1}); err == nil {
		t.Error("want error on a closed socket")
	}
	if done, err := c.handle([]byte{opIndication}); !done || err == nil {
		t.Errorf("failed reply: done=%v err=%v", done, err)
	}

	// An expired deadline.
	c, _ = fakeTrain(t)
	c.timeout = 0
	if err := c.Write([]byte{1}); !errors.Is(err, unix.ETIMEDOUT) {
		t.Errorf("got %v, want timeout", err)
	}
}
