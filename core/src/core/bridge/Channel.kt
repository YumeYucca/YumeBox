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

@file:Suppress("UnusedSymbol")

package com.github.yumeyucca.yumebox.core.bridge

import androidx.annotation.Keep
import java.io.Closeable

/**
 * The socketpair control channel to the core child process ([NativeProcess.channelFd]). It is a SOCK_SEQPACKET socket,
 * so one write is one read (no framing needed), and each message can carry a single file descriptor via SCM_RIGHTS —
 * this is how the TUN fd is handed to the core in the non-root VpnService path.
 *
 * YumeBox's equivalent of CFA's `AndroidChannel`. This is a thin fd wrapper; message framing and the command vocabulary
 * live in the Kotlin layer above it.
 */
@Keep
class Channel(private val fd: Int) : Closeable {
    @Volatile private var closing = false
    @Volatile private var closed = false
    private val readLock = Any()
    private val writeLock = Any()
    private val closeLock = Any()
    private val fdHolder = IntArray(1)

    /**
     * Read one datagram into [buffer] at [offset]/[length]. Returns the number of bytes read (0 means the peer closed
     * the channel). If the peer attached a descriptor, it is returned; otherwise the returned fd is -1.
     */
    fun readMessage(buffer: ByteArray, offset: Int, length: Int): ReadResult {
        requireSlice(buffer, offset, length)
        synchronized(readLock) {
            requireOpen()
            fdHolder[0] = -1
            val count = nativeReadMessage(fd, buffer, offset, length, fdHolder)
            return ReadResult(count = count, fd = fdHolder[0])
        }
    }

    /**
     * Write one datagram from [buffer] at [offset]/[length], optionally attaching [attachFd] via SCM_RIGHTS (pass -1
     * for no descriptor). Returns the number of bytes written.
     */
    fun writeMessage(buffer: ByteArray, offset: Int, length: Int, attachFd: Int = -1): Int {
        requireSlice(buffer, offset, length)
        synchronized(writeLock) {
            requireOpen()
            return nativeWriteMessage(fd, buffer, offset, length, attachFd)
        }
    }

    /**
     * Two-phase close: [nativeShutdown] wakes any thread blocked in `recvmsg`/`sendmsg` while [fd] is still valid, and
     * acquiring [readLock] + [writeLock] before closing [fd] prevents descriptor-number reuse races with in-flight JNI
     * calls.
     */
    override fun close() {
        // The whole two-phase close runs under closeLock: a second concurrent caller must not return
        // before the descriptor is released, or it may act as though the channel were already reaped.
        synchronized(closeLock) {
            if (closed) return
            closing = true
            nativeShutdown(fd)
            synchronized(readLock) {
                synchronized(writeLock) {
                    if (!closed) {
                        closed = true
                        android.os.ParcelFileDescriptor.adoptFd(fd).close()
                    }
                }
            }
        }
    }

    private fun requireOpen() {
        check(!closing && !closed) { "Channel is closed" }
    }

    private fun requireSlice(buffer: ByteArray, offset: Int, length: Int) {
        require(offset >= 0 && length >= 0 && offset <= buffer.size - length) {
            "Invalid buffer slice: offset=$offset length=$length size=${buffer.size}"
        }
    }

    data class ReadResult(val count: Int, val fd: Int)

    companion object {
        init {
            CompatNative.ensureLoaded()
        }

        @JvmStatic
        private external fun nativeReadMessage(
            fd: Int,
            buffer: ByteArray,
            offset: Int,
            length: Int,
            fdHolder: IntArray,
        ): Int

        @JvmStatic
        private external fun nativeWriteMessage(
            fd: Int,
            buffer: ByteArray,
            offset: Int,
            length: Int,
            attachFd: Int,
        ): Int

        @JvmStatic private external fun nativeShutdown(fd: Int)
    }
}
