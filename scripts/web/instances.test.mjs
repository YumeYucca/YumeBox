import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import test from 'node:test'
import {runInNewContext} from 'node:vm'

function renderer() {
  const window = {}
  runInNewContext(readFileSync(new URL('./instances.js', import.meta.url), 'utf8'), {window})
  const gl = {
    FLOAT: 0x1406,
    TRIANGLE_STRIP: 5,
    draws: 0,
    scissor(x, y, w, h) { this.clip = [x, y, w, h] },
    drawArraysInstanced(mode, first, vertices, count) {
      assert.deepEqual([mode, first, vertices], [5, 0, 4])
      this.count = count
      this.draws++
    },
    allocations: 0, writes: 0,
    createVertexArray() { this.allocations++; return {offsets: [], enabled: [], divisors: []} },
    bindVertexArray(array) { this.bound = array },
    enableVertexAttribArray(i) { this.bound.enabled[i] = true },
    vertexAttribDivisor(i, divisor) { this.bound.divisors[i] = divisor },
    vertexAttribPointer(i, width, type, normalized, stride, offset) {
      this.writes++
      assert.equal(width, 4)
      assert.equal(type, this.FLOAT)
      assert.equal(normalized, false)
      assert.equal(stride, 224)
      this.bound.offsets[i] = offset
    }
  }
  return {gl, bind: (buffer, start, x = 0, count = 1) =>
    window.yumeboxDrawInstances(gl, buffer, start * 224, 224, x, 7, 54, 65, count)}
}

test('each damage rectangle draws even when the batch reuses its vertex state', () => {
  const {gl, bind} = renderer()
  const buffer = {}
  bind(buffer, 4, 1, 10)
  assert.deepEqual(gl.clip, [1, 7, 54, 65])
  assert.equal(gl.count, 10)
  bind(buffer, 4, 80, 6)
  assert.deepEqual(gl.clip, [80, 7, 54, 65])
  assert.equal(gl.count, 6)
  assert.equal(gl.writes, 14)
  assert.equal(gl.draws, 2)
})

test('instance offsets stay relative to their buffer across frames and context restoration', () => {
  const {gl, bind} = renderer()
  const buffer = {}
  assert.ok(bind(buffer, 3))
  const first = gl.bound
  bind(buffer, 9)
  assert.notEqual(first, gl.bound)
  bind(buffer, 3)
  assert.equal(first, gl.bound)
  assert.equal(gl.writes, 28)
  bind({}, 3)
  assert.notEqual(first, gl.bound)
  assert.equal(gl.writes, 42)
})

test('scrolling recycles a bounded number of VAOs without stale attributes', () => {
  const {gl, bind} = renderer()
  const buffer = {}
  for (let i = 0; i < 1024; i++) {
    const start = (i * 17) % 877
    assert.ok(bind(buffer, start))
    for (let j = 0; j < 14; j++) {
      assert.equal(gl.bound.enabled[j], true)
      assert.equal(gl.bound.divisors[j], 1)
      assert.equal(gl.bound.offsets[j], start * 224 + j * 16)
    }
  }
  assert.ok(gl.allocations <= 256)
})

test('a failed allocation leaves MyGo free to bind its standard array', () => {
  const {gl, bind} = renderer()
  const buffer = {}
  const create = gl.createVertexArray
  gl.createVertexArray = () => null
  assert.equal(bind(buffer, 0), false)
  assert.equal(gl.draws, 0)
  assert.equal(gl.writes, 0)
  gl.createVertexArray = create
  assert.ok(bind(buffer, 0))
  assert.equal(gl.writes, 14)
})
