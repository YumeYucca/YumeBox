// Each MyGo batch starts at a different offset in the same streaming buffer.
// Replacing the buffer's storage keeps its identity and all VAO bindings.
// A restored WebGL context gets a new buffer and therefore an empty cache.
window.yumeboxDrawInstances = (() => {
  const buffers = new WeakMap()
  const capacity = 256

  function bind(gl, buffer, offset, stride) {
    let cache = buffers.get(buffer)
    if (!cache) {
      cache = new Map()
      buffers.set(buffer, cache)
    }
    let array = cache.get(offset)
    if (array) {
      gl.bindVertexArray(array)
      return true
    }

    // MyGo has already bound ARRAY_BUFFER. Only the instance offset varies.
    // Recycle the oldest VAO instead of allocating on every scroll position.
    if (cache.size === capacity) {
      const oldest = cache.keys().next().value
      array = cache.get(oldest)
      cache.delete(oldest)
      gl.bindVertexArray(array)
    } else {
      array = gl.createVertexArray()
      if (!array) return false
      gl.bindVertexArray(array)
      for (let i = 0; i < stride / 16; i++) {
        gl.enableVertexAttribArray(i)
        gl.vertexAttribDivisor(i, 1)
      }
    }
    for (let i = 0; i < stride / 16; i++)
      gl.vertexAttribPointer(i, 4, gl.FLOAT, false, stride, offset + 16 * i)
    cache.set(offset, array)
    return true
  }

  // Submit each clipped batch in the same WASM call as its vertex state.
  return (gl, buffer, offset, stride, x, y, w, h, count) => {
    if (!bind(gl, buffer, offset, stride)) return false
    gl.scissor(x, y, w, h)
    gl.drawArraysInstanced(gl.TRIANGLE_STRIP, 0, 4, count)
    return true
  }
})()
