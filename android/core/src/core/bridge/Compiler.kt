/*
 * This file is part of YumeBox.
 *
 * YumeBox is free software: you can redistribute it and/or modify
 * it under the terms of the GNU Affero General Public License as
 * published by the Free Software Foundation, either version 3 of the
 * License.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
 * GNU Affero General Public License for more details.
 *
 * You should have received a copy of the GNU Affero General Public License
 * along with this program. If not, see <https://www.gnu.org/licenses/>.
 *
 * Copyright (c)  YumeYucca 2025 - Present
 *
 */

package com.github.yumeyucca.yumebox.core.bridge

import androidx.annotation.Keep

/**
 * The config compiler (liboverride, Rust). Compiles a profile + its override chain into the complete final mihomo
 * config, in-process. This is the only surviving native binding on the app side: the core itself runs out-of-process,
 * so the compiled config is streamed to it — nothing is loaded into this process.
 */
@Keep
object Compiler {
    init {
        System.loadLibrary("override")
    }

    /** Returns `finalYaml` from a CompileRequest, preserving the source verbatim in passthrough mode. */
    external fun nativeCompile(requestJson: String): String

    /** Compiles an age-encrypted source with overrides. The result is returned in memory as `configRaw` JSON. */
    external fun nativeCompileRaw(requestJson: String): String

    /** Bind provider paths and isolate previews on a launch-only copy, before starting the kernel. */
    external fun nativePrepareHost(yaml: String, profileDir: String, preview: Boolean): ByteArray
}
