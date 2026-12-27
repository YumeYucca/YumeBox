// Only the standalone panel has a controller login. Keep the reconnect
// decision synchronous so disconnect also wins against a pending save.
window.yumeboxController = (() => {
  const name = 'yumebox.Web.controller'
  const encode = text => new TextEncoder().encode(text)

  function record(mode, operation) {
    return new Promise((resolve, reject) => {
      const open = indexedDB.open(name, 1)
      open.onupgradeneeded = () => open.result.createObjectStore('login')
      open.onerror = open.onblocked = reject
      open.onsuccess = () => {
        const db = open.result
        try {
          const tx = db.transaction('login', mode)
          const request = operation(tx.objectStore('login'))
          tx.oncomplete = () => resolve(request?.result)
          tx.onabort = reject
        } catch (err) {
          reject(err)
        } finally {
          db.close()
        }
      }
    })
  }

  async function load() {
    let address = ''
    try {
      const raw = localStorage.getItem(name)
      const saved = JSON.parse(raw)
      if (typeof saved?.address !== 'string' || !saved.address) return null
      address = saved.address
      if (!saved.reconnect) return { address }
      if (!saved.protected) return { address, reconnect: true }
      const { key, iv, ciphertext } = await record('readonly', store => store.get('current'))
      const data = await crypto.subtle.decrypt({ name: 'AES-GCM', iv, additionalData: encode(address) }, key, ciphertext)
      if (localStorage.getItem(name) !== raw) return null
      return { address, secret: new TextDecoder().decode(data), reconnect: true }
    } catch {
      return { address }
    }
  }

  async function save(address, secret, reconnect) {
    try {
      // A per-tab counter cannot order writes from different tabs. Give
      // each operation a distinct record, even for the same address.
      const iv = crypto.getRandomValues(new Uint8Array(12))
      const pending = JSON.stringify({ address, reconnect: reconnect && !secret, id: Array.from(iv) })
      localStorage.setItem(name, pending)
      const current = () => localStorage.getItem(name) === pending
      if (!reconnect || !secret) {
        await record('readwrite', store => current() && store.delete('current'))
        return
      }
      // Never fall back to storing a plaintext key. Bind the encrypted
      // credential to the exact endpoint that accepted it.
      const key = await crypto.subtle.generateKey({ name: 'AES-GCM', length: 256 }, false, ['encrypt', 'decrypt'])
      const ciphertext = await crypto.subtle.encrypt({ name: 'AES-GCM', iv, additionalData: encode(address) }, key, encode(secret))
      if (!current()) return
      await record('readwrite', store => current() && store.put({ key, iv, ciphertext }, 'current'))
      if (current()) {
        localStorage.setItem(name, JSON.stringify({ address, reconnect: true, protected: true, id: Array.from(iv) }))
      }
    } catch {
      // Private browsing or an insecure origin can deny persistent storage.
      // The live connection is still usable.
    }
  }

  return { load, save }
})()
