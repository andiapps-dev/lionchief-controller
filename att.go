// SPDX-License-Identifier: AGPL-3.0-or-later

package main

// A minimal BLE ATT client over a kernel L2CAP socket -- just enough to write
// one characteristic on the train. This replaces shelling out to gatttool,
// which BlueZ deprecated and newer distro packages no longer ship.
//
// The adapter must already be powered with LE enabled; bluetoothd normally does that;
// without it see contrib/systemd/.

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

const (
	attCID = 4 // fixed L2CAP channel for ATT on LE

	addrTypeLEPublic = 1
	addrTypeLERandom = 2

	opErrorResponse      = 0x01
	opExchangeMTURequest = 0x02
	opExchangeMTUReply   = 0x03
	opWriteRequest       = 0x12
	opWriteResponse      = 0x13
	opNotification       = 0x1b
	opIndication         = 0x1d
	opConfirmation       = 0x1e

	attErrNotSupported = 0x06
	attDefaultMTU      = 23

	trainHandle = 0x0025
)

// attConn is an open ATT channel. fd is a SOCK_SEQPACKET socket, so each
// read returns exactly one ATT PDU.
type attConn struct {
	fd      int
	timeout time.Duration
}

// parseMAC turns "AA:BB:CC:DD:EE:FF" into bytes in the order written;
// unix.SockaddrL2 does the on-wire reversal itself.
func parseMAC(mac string) ([6]uint8, error) {
	var out [6]uint8
	parts := strings.Split(mac, ":")
	if len(parts) != len(out) {
		return out, fmt.Errorf("invalid MAC address %q", mac)
	}
	for i, p := range parts {
		b, err := hex.DecodeString(p)
		if err != nil || len(b) != 1 {
			return out, fmt.Errorf("invalid MAC address %q", mac)
		}
		out[i] = b[0]
	}
	return out, nil
}

// wait blocks until the socket is ready for events or the deadline passes.
// EINTR is routine under the Go runtime, so it just polls again.
func (c *attConn) wait(events int16, deadline time.Time) error {
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return unix.ETIMEDOUT
		}
		fds := []unix.PollFd{{Fd: int32(c.fd), Events: events}}
		n, err := unix.Poll(fds, int(remaining.Milliseconds())+1)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
	}
}

func (c *attConn) send(pdu []byte) error {
	_, err := unix.Write(c.fd, pdu)
	return err
}

// Write performs an ATT Write Request and waits for the train to acknowledge.
func (c *attConn) Write(value []byte) error {
	pdu := binary.LittleEndian.AppendUint16([]byte{opWriteRequest}, trainHandle)
	if err := c.send(append(pdu, value...)); err != nil {
		return fmt.Errorf("write request: %w", err)
	}

	deadline := time.Now().Add(c.timeout)
	buf := make([]byte, 512)
	for {
		if err := c.wait(unix.POLLIN, deadline); err != nil {
			return fmt.Errorf("waiting for write response: %w", err)
		}
		n, err := unix.Read(c.fd, buf)
		if errors.Is(err, unix.EAGAIN) || errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return fmt.Errorf("read: %w", err)
		}
		if n == 0 {
			return errors.New("connection closed by train")
		}
		done, err := c.handle(buf[:n])
		if done {
			return err
		}
	}
}

// handle processes one incoming PDU while a write is outstanding. done means
// the write has finished, successfully or not. With no Bluetooth daemon
// running, anything the train asks of us has to be answered here.
func (c *attConn) handle(pdu []byte) (done bool, err error) {
	op := pdu[0]
	switch {
	case op == opWriteResponse:
		return true, nil
	case op == opErrorResponse:
		if len(pdu) >= 5 && pdu[1] == opWriteRequest {
			return true, fmt.Errorf("train rejected write: ATT error 0x%02x", pdu[4])
		}
		return false, nil
	case op == opExchangeMTURequest:
		err = c.send([]byte{opExchangeMTUReply, attDefaultMTU, 0})
	case op == opIndication:
		err = c.send([]byte{opConfirmation})
	case op == opNotification:
		return false, nil
	case op&0x01 == 0 && op&0x40 == 0 && op != opConfirmation:
		// Any other request: say we don't support it. Commands (bit 6
		// set) get no reply.
		err = c.send([]byte{opErrorResponse, op, 0, 0, attErrNotSupported})
	}
	if err != nil {
		return true, fmt.Errorf("reply to train: %w", err)
	}
	return false, nil
}

func (c *attConn) Close() error {
	return unix.Close(c.fd)
}
