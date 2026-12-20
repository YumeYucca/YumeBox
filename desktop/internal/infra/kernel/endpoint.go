// SPDX-License-Identifier: AGPL-3.0-only
package kernel

import "net"

// Endpoint allocates a free loopback HTTP controller address for a local kernel.
func Endpoint() (string, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer listener.Close()
	return listener.Addr().String(), nil
}
