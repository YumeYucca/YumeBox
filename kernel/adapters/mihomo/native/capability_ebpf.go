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

// The eBPF listener only exists in kernels that ship listener/sing_ebpf;
// importing it makes a mismatched with_ebpf build fail instead of advertising
// an unavailable capability.
import _ "github.com/metacubex/mihomo/listener/sing_ebpf"

const descriptorExtraCapabilities uint32 = uint32(C.KERNEL_CAP_EBPF)
