/**
 * Offline cache utility — wraps IndexedDB so flashcard and grammar study data
 * remains available when the user loses connectivity (commute, airplane mode).
 *
 * Strategy:
 *   - Online: data flows from the API as usual; we mirror it into IndexedDB.
 *   - Offline: API calls fail; callers fall back to getFromCache().
 *   - Reconnect: a 'online' event listener re-fetches stale data and refreshes
 *     the cache (background sync, no user action needed).
 *
 * The service worker (vite-plugin-pwa / workbox) handles caching the app shell
 * (JS/CSS/HTML). This module handles *data* caching, which workbox cannot do
 * generically because study data is user-specific and JSON-shaped.
 */

const DB_NAME = 'xinchao-offline'
const DB_VERSION = 1
const STORE_DECKS = 'decks'
const STORE_CARDS = 'cards'
const STORE_GRAMMAR = 'grammar'
const TTL_MS = 5 * 60 * 1000 // 5 minutes — data older than this is stale

// ─── Open DB ────────────────────────────────────────────────────────────────

function openDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(DB_NAME, DB_VERSION)
    req.onupgradeneeded = () => {
      const db = req.result
      if (!db.objectStoreNames.contains(STORE_DECKS)) {
        db.createObjectStore(STORE_DECKS, { keyPath: 'id' })
      }
      if (!db.objectStoreNames.contains(STORE_CARDS)) {
        db.createObjectStore(STORE_CARDS, { keyPath: 'id' })
      }
      if (!db.objectStoreNames.contains(STORE_GRAMMAR)) {
        db.createObjectStore(STORE_GRAMMAR, { keyPath: 'id' })
      }
    }
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error)
  })
}

// ─── Cache metadata ─────────────────────────────────────────────────────────

interface CacheMeta { ts: number }

async function getMeta(db: IDBDatabase, store: string): Promise<CacheMeta | null> {
  return new Promise((resolve) => {
    const tx = db.transaction(store, 'readonly')
    const r = tx.objectStore(store).get('__meta__')
    r.onsuccess = () => resolve((r.result as CacheMeta) || null)
    r.onerror = () => resolve(null)
  })
}

async function setMeta(db: IDBDatabase, store: string, ts: number) {
  return new Promise<void>((resolve, reject) => {
    const tx = db.transaction(store, 'readwrite')
    tx.objectStore(store).put({ _id: '__meta__', ts })
    tx.oncomplete = () => resolve()
    tx.onerror = () => reject(tx.error)
  })
}

function isFresh(meta: CacheMeta | null): boolean {
  return !!meta && Date.now() - meta.ts < TTL_MS
}

// ─── Public API ─────────────────────────────────────────────────────────────

/** Mirror a list of flashcard decks into the cache (called after a successful API fetch). */
export async function cacheDecks(decks: unknown[]): Promise<void> {
  const db = await openDB()
  const store = db.transaction(STORE_DECKS, 'readwrite').objectStore(STORE_DECKS)
  for (const d of decks) store.put(d)
  await setMeta(db, STORE_DECKS, Date.now())
}

/** Mirror flashcard cards of a deck into the cache. */
export async function cacheCards(cards: unknown[]): Promise<void> {
  const db = await openDB()
  const store = db.transaction(STORE_CARDS, 'readwrite').objectStore(STORE_CARDS)
  for (const c of cards) store.put(c)
  await setMeta(db, STORE_CARDS, Date.now())
}

/** Mirror a list of grammar points into the cache. */
export async function cacheGrammarPoints(points: unknown[]): Promise<void> {
  const db = await openDB()
  const store = db.transaction(STORE_GRAMMAR, 'readwrite').objectStore(STORE_GRAMMAR)
  for (const p of points) store.put(p)
  await setMeta(db, STORE_GRAMMAR, Date.now())
}

/**
 * Read flashcard decks from the cache. Returns null if the cache is stale or
 * empty — the caller should then attempt a network fetch.
 */
export async function getDecksFromCache(): Promise<unknown[] | null> {
  const db = await openDB()
  const meta = await getMeta(db, STORE_DECKS)
  if (!isFresh(meta)) return null
  return new Promise((resolve) => {
    const out: unknown[] = []
    const tx = db.transaction(STORE_DECKS, 'readonly')
    const r = tx.objectStore(STORE_DECKS).openCursor()
    r.onsuccess = () => {
      const c = r.result as IDBCursorWithValue
      if (c) {
        const v = c.value as Record<string, unknown>
        if (v._id !== '__meta__') out.push(v)
        c.continue()
      } else {
        resolve(out)
      }
    }
    r.onerror = () => resolve(null)
  })
}

/** Read flashcard cards of a deck from the cache. */
export async function getCardsFromCache(deckId: number): Promise<unknown[] | null> {
  const db = await openDB()
  const meta = await getMeta(db, STORE_CARDS)
  if (!isFresh(meta)) return null
  return new Promise((resolve) => {
    const out: unknown[] = []
    const tx = db.transaction(STORE_CARDS, 'readonly')
    const r = tx.objectStore(STORE_CARDS).openCursor()
    r.onsuccess = () => {
      const c = r.result as IDBCursorWithValue
      if (c) {
        const v = c.value as Record<string, unknown>
        if (v._id !== '__meta__' && v.deck_id === deckId) out.push(v)
        c.continue()
      } else {
        resolve(out)
      }
    }
    r.onerror = () => resolve(null)
  })
}

/** Read grammar points from the cache. */
export async function getGrammarFromCache(): Promise<unknown[] | null> {
  const db = await openDB()
  const meta = await getMeta(db, STORE_GRAMMAR)
  if (!isFresh(meta)) return null
  return new Promise((resolve) => {
    const out: unknown[] = []
    const tx = db.transaction(STORE_GRAMMAR, 'readonly')
    const r = tx.objectStore(STORE_GRAMMAR).openCursor()
    r.onsuccess = () => {
      const c = r.result as IDBCursorWithValue
      if (c) {
        const v = c.value as Record<string, unknown>
        if (v._id !== '__meta__') out.push(v)
        c.continue()
      } else {
        resolve(out)
      }
    }
    r.onerror = () => resolve(null)
  })
}

/** Clear all cached data (e.g. on logout). */
export async function clearCache(): Promise<void> {
  const db = await openDB()
  for (const store of [STORE_DECKS, STORE_CARDS, STORE_GRAMMAR]) {
    await new Promise<void>((resolve, reject) => {
      const tx = db.transaction(store, 'readwrite')
      tx.objectStore(store).clear()
      tx.oncomplete = () => resolve()
      tx.onerror = () => reject(tx.error)
    })
  }
}

/** True if the browser reports it is online. */
export function isOnline(): boolean {
  return navigator.onLine
}

/**
 * Wrap an API fetch: try network first; on failure (offline) fall back to the
 * IndexedDB cache. The `cacheWriter` is invoked on a successful network fetch
 * so the cache stays warm.
 */
export async function fetchWithOfflineFallback<T>(
  networkFn: () => Promise<T>,
  cacheFn: () => Promise<T | null>,
  cacheWriter?: (data: T) => Promise<void>,
): Promise<T> {
  try {
    const data = await networkFn()
    if (cacheWriter) await cacheWriter(data)
    return data
  } catch {
    const cached = await cacheFn()
    if (cached !== null) return cached
    throw new Error('OFFLINE_NO_CACHE')
  }
}
