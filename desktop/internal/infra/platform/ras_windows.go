// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package platform

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var rasEnum = windows.NewLazySystemDLL("rasapi32.dll").NewProc("RasEnumEntriesW")

// RASENTRYNAMEW includes the phonebook path on the Windows versions we support.
type rasEntryName struct {
	size          uint32
	name          [257]uint16
	flags         uint32
	phonebookPath [261]uint16
}

func rasProxyConnections(ctx context.Context) ([]string, error) {
	if err := rasEnum.Find(); err != nil {
		return nil, nil
	}
	const bufferTooSmall = 603
	entrySize := uint32(unsafe.Sizeof(rasEntryName{}))
	entries := make([]rasEntryName, 1)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		entries[0].size = entrySize
		size := uint32(len(entries)) * entrySize
		var n uint32
		code, _, _ := rasEnum.Call(0, 0, uintptr(unsafe.Pointer(&entries[0])),
			uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&n)))
		if code == bufferTooSmall && size > uint32(len(entries))*entrySize && size <= 8<<20 {
			entries = make([]rasEntryName, (size+entrySize-1)/entrySize)
			continue
		}
		if code != 0 {
			return nil, fmt.Errorf("RAS · %w", windows.Errno(code))
		}
		if n > uint32(len(entries)) {
			return nil, errors.New("RAS returned an invalid connection count")
		}
		names := make([]string, 0, n)
		for _, item := range entries[:n] {
			if name := windows.UTF16ToString(item.name[:]); name != "" && !hasConnection(names, name) {
				names = append(names, name)
			}
		}
		slices.Sort(names)
		return names, nil
	}
}

func hasConnection(connections []string, name string) bool {
	return slices.ContainsFunc(connections, func(candidate string) bool { return strings.EqualFold(candidate, name) })
}
