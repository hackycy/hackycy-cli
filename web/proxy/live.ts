export interface LiveEvent {
  eventId: string
  type: string
  environmentId?: string
  relatedId?: string
}

export interface LiveSource {
  readonly readyState: number
  onopen: (() => void) | null
  onerror: (() => void) | null
  onmessage: ((event: MessageEvent) => void) | null
  addEventListener: (type: string, listener: (event: MessageEvent) => void) => void
  close: () => void
}

export interface LiveHandlers {
  onNotify: (event: LiveEvent) => void
  onReconnect: () => void
  onDisconnect: (closed: boolean) => void
}

export interface LiveOptions {
  environmentId?: string
  create?: (url: string) => LiveSource
  recentLimit?: number
}

const eventNames = ['session', 'environment', 'members']

function browserSource(url: string): LiveSource {
  return new EventSource(url) as unknown as LiveSource
}

// Parse an SSE data payload defensively. Only the event type, event ID and
// disclosable identifiers are kept; everything else is ignored so a page
// never renders notification content as state.
export function parseLiveEvent(data: unknown): LiveEvent | undefined {
  if (typeof data !== 'string')
    return undefined
  let parsed: unknown
  try {
    parsed = JSON.parse(data)
  }
  catch {
    return undefined
  }
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed))
    return undefined
  const record = parsed as Record<string, unknown>
  if (typeof record.eventId !== 'string' || !record.eventId || typeof record.type !== 'string' || !record.type)
    return undefined
  if (record.environmentId !== undefined && (typeof record.environmentId !== 'string' || !record.environmentId))
    return undefined
  if (record.relatedId !== undefined && (typeof record.relatedId !== 'string' || !record.relatedId))
    return undefined
  return {
    eventId: record.eventId,
    type: record.type,
    ...(typeof record.environmentId === 'string' ? { environmentId: record.environmentId } : {}),
    ...(typeof record.relatedId === 'string' ? { relatedId: record.relatedId } : {}),
  }
}

// Notifications are hints to requery, never state. Duplicate event IDs and
// events scoped to another environment are dropped; disconnect and reconnect
// are reported so the caller can pause edits and refresh permissions.
export function connectEvents(url: string, handlers: LiveHandlers, options: LiveOptions = {}): () => void {
  const create = options.create ?? browserSource
  const source = create(url)
  const seen = new Set<string>()
  const order: string[] = []
  const limit = options.recentLimit ?? 64
  let stopped = false
  let disconnected = false

  function receive(raw: unknown) {
    if (stopped)
      return
    const event = parseLiveEvent(raw)
    if (!event)
      return
    if (options.environmentId && event.environmentId !== options.environmentId)
      return
    if (seen.has(event.eventId))
      return
    seen.add(event.eventId)
    order.push(event.eventId)
    if (order.length > limit)
      seen.delete(order.shift() as string)
    handlers.onNotify(event)
  }

  source.onopen = () => {
    if (stopped)
      return
    if (disconnected) {
      disconnected = false
      handlers.onReconnect()
    }
  }
  source.onerror = () => {
    if (stopped)
      return
    const closed = source.readyState === 2
    disconnected = true
    handlers.onDisconnect(closed)
  }
  const listener = (event: MessageEvent) => receive(event.data)
  source.onmessage = listener
  for (const name of eventNames)
    source.addEventListener(name, listener)

  return () => {
    if (stopped)
      return
    stopped = true
    source.onopen = null
    source.onerror = null
    source.onmessage = null
    source.close()
  }
}

export interface LiveBus {
  subscribe: (listener: (event?: LiveEvent) => void) => () => void
  emit: (event?: LiveEvent) => void
}

// A synchronous fan-out lets pages invalidate in-flight reads before their
// late responses can repopulate data under old permissions.
export function createLiveBus(): LiveBus {
  const listeners = new Set<(event?: LiveEvent) => void>()
  return {
    subscribe(listener) {
      listeners.add(listener)
      return () => {
        listeners.delete(listener)
      }
    },
    emit(event) {
      for (const listener of [...listeners])
        listener(event)
    },
  }
}
