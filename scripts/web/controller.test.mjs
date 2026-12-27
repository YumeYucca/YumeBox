import assert from 'node:assert/strict'
import { webcrypto } from 'node:crypto'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { runInNewContext } from 'node:vm'

const script = readFileSync(new URL('../../webpage/controller.js', import.meta.url), 'utf8')
const address = 'http://127.0.0.1:9090'

function delayedOpen() {
  let resolve
  const promise = new Promise(done => { resolve = done })
  return { promise, resolve }
}

// Independent page contexts share browser storage. Delay one IndexedDB
// request to reproduce a tab finishing a save after another tab signed out.
function browser() {
  const values = new Map()
  const records = new Map()
  const localStorage = {
    getItem: key => values.get(key) ?? null,
    setItem: (key, value) => values.set(key, value),
  }
  function tab(onOpen = queueMicrotask) {
    const indexedDB = {
      open() {
        const req = { result: {
          transaction() {
            const tx = { objectStore: () => ({
              get: id => ({ result: records.get(id) }),
              put: (value, id) => records.set(id, value),
              delete: id => records.delete(id),
            }) }
            queueMicrotask(() => tx.oncomplete())
            return tx
          },
          close() {},
        } }
        onOpen(() => req.onsuccess())
        return req
      },
    }
    const window = {}
    runInNewContext(script, { window, indexedDB, localStorage, crypto: webcrypto, TextEncoder, TextDecoder })
    return window.yumeboxController
  }
  return { tab, values, records }
}

test('a pending save in another tab cannot bring back a disconnected key', async () => {
  const { tab, records } = browser()
  const { promise, resolve } = delayedOpen()
  const saving = tab(resolve).save(address, 'pending-key', true)
  const finish = await promise
  await tab().save(address, '', false)
  finish()
  await saving
  const saved = await tab().load()
  assert.equal(saved.address, address)
  assert.ok(!saved.reconnect && !saved.secret)
  assert.equal(records.size, 0)
})

test('a slow save cannot overwrite credentials for a newer controller', async () => {
  const { tab, values } = browser()
  const { promise, resolve } = delayedOpen()
  const saving = tab(resolve).save(address, 'old-key', true)
  const finish = await promise
  await tab().save('http://localhost:9091', 'new-key', true)
  finish()
  await saving
  const saved = await tab().load()
  assert.equal(saved.address, 'http://localhost:9091')
  assert.equal(saved.secret, 'new-key')
  assert.ok(![...values.values()].some(value => value.includes('new-key')))
})
