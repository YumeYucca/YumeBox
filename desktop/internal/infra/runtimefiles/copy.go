// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

// Package runtimefiles stages immutable application assets for Mihomo.
package runtimefiles

import (
	"io"
	"os"
	"path/filepath"
	"time"
)

// Copy publishes a complete file and preserves the source timestamp so a
// subsequent launch can distinguish packaged data from a user update.
func Copy(src *os.File, info os.FileInfo, dest string) error {
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".resource-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	n, err := io.Copy(tmp, io.LimitReader(src, info.Size()))
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if n != info.Size() {
		return io.ErrUnexpectedEOF
	}
	if err := os.Chtimes(tmp.Name(), time.Now(), info.ModTime()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dest)
}
