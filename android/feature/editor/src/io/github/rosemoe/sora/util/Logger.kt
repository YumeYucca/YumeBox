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

package io.github.rosemoe.sora.util

import android.util.Log
import java.util.Locale

/**
 * `io.github.rosemoe:language-textmate` ships a tm4e fork whose logging goes through sora-editor's `Logger`, which
 * lives in the `io.github.rosemoe:editor` artifact that YumeBox does not ship. `Grammar` initializes its static
 * `LOGGER` field with [instance], so the class must exist at runtime; this file supplies the subset the fork calls,
 * mapped to [android.util.Log].
 *
 * Do not use it from first-party code.
 */
class Logger private constructor(private val tag: String) {
    fun d(message: String, vararg args: Any?) {
        Log.d(tag, format(message, args))
    }

    fun i(message: String) {
        Log.i(tag, message)
    }

    fun w(message: String, vararg args: Any?) {
        Log.w(tag, format(message, args))
    }

    fun e(message: String) {
        Log.e(tag, message)
    }

    fun e(message: String, throwable: Throwable) {
        Log.e(tag, message, throwable)
    }

    companion object {
        @JvmStatic fun instance(tag: String): Logger = Logger(tag)

        /** Formatting is best effort: a malformed placeholder must not crash the editor path. */
        private fun format(message: String, args: Array<out Any?>): String =
            if (args.isEmpty()) {
                message
            } else {
                runCatching { String.format(Locale.ROOT, message, *args) }.getOrDefault(message)
            }
    }
}
