// SPDX-License-Identifier: AGPL-3.0-or-later

package main

// The only code that needs a real Bluetooth adapter, kept apart so the rest
// can be tested (and coverage measured) without one.

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// dialATT opens an ATT channel to an LE peripheral.
func dialATT(mac [6]uint8, addrType uint8, connectTimeout, ioTimeout time.Duration) (*attConn, error) {
	fd, err := unix.Socket(unix.AF_BLUETOOTH, unix.SOCK_SEQPACKET|unix.SOCK_NONBLOCK|unix.SOCK_CLOEXEC, unix.BTPROTO_L2CAP)
	if err != nil {
		return nil, fmt.Errorf("open L2CAP socket: %w", err)
	}
	c := &attConn{fd: fd, timeout: ioTimeout}
	if err := c.connect(mac, addrType, connectTimeout); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

func (c *attConn) connect(mac [6]uint8, addrType uint8, timeout time.Duration) error {
	// Binding with an LE address type and the ATT CID is what tells the
	// kernel this is an LE connection rather than classic Bluetooth.
	if err := unix.Bind(c.fd, &unix.SockaddrL2{CID: attCID, AddrType: addrTypeLEPublic}); err != nil {
		return fmt.Errorf("bind L2CAP socket: %w", err)
	}
	err := unix.Connect(c.fd, &unix.SockaddrL2{CID: attCID, Addr: mac, AddrType: addrType})
	if err == nil {
		return nil
	}
	if !errors.Is(err, unix.EINPROGRESS) && !errors.Is(err, unix.EINTR) {
		return fmt.Errorf("connect: %w", err)
	}
	if err := c.wait(unix.POLLOUT, time.Now().Add(timeout)); err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	soErr, err := unix.GetsockoptInt(c.fd, unix.SOL_SOCKET, unix.SO_ERROR)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	if soErr != 0 {
		return fmt.Errorf("connect: %w", unix.Errno(soErr))
	}
	return nil
}

// trainDialer returns a function that opens a connection to the train. The
// LE address type is public unless LIONCHIEF_ADDR_TYPE is "random".
func trainDialer(mac [6]uint8) func() (trainLink, error) {
	addrType := uint8(addrTypeLEPublic)
	if strings.EqualFold(strings.TrimSpace(os.Getenv("LIONCHIEF_ADDR_TYPE")), "random") {
		addrType = addrTypeLERandom
	}
	return func() (trainLink, error) {
		conn, err := dialATT(mac, addrType, connectTimeout, writeTimeout)
		if err != nil {
			return nil, err // not a typed nil in the interface
		}
		return conn, nil
	}
}
