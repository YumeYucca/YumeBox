// SPDX-License-Identifier: AGPL-3.0-only
package kernel

import (
	"golang.org/x/sys/unix"
	"os"
)

// Both Rust CLIs reopen the config by name. A sealed anonymous file keeps the
// decrypted bytes out of the working directory and the process arguments.
func memoryConfig(raw []byte) (*os.File, error) {
	fd, err := unix.MemfdCreate("yumebox", unix.MFD_CLOEXEC|unix.MFD_ALLOW_SEALING)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), "yumebox")
	if _, err = f.Write(raw); err == nil {
		_, err = f.Seek(0, 0)
	}
	if err == nil {
		_, err = unix.FcntlInt(f.Fd(), unix.F_ADD_SEALS, unix.F_SEAL_WRITE|unix.F_SEAL_GROW|unix.F_SEAL_SHRINK|unix.F_SEAL_SEAL)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
