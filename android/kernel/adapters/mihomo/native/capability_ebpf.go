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

//go:build with_ebpf

package main

/*
#include "kernel_abi.h"
*/
import "C"

// GoCoreBuilder checks that the selected mihomo source actually ships
// listener/sing_ebpf before building with with_ebpf, so a mismatched build
// fails instead of advertising an unavailable capability. Keep this file free
// of the optional package import so go mod tidy succeeds for sources without it.
const descriptorExtraCapabilities uint32 = uint32(C.KERNEL_CAP_EBPF)
