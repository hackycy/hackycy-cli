import type { LiveEvent, LiveSource } from './live'
import { describe, expect, it } from 'vitest'
import { connectEvents, createLiveBus, parseLiveEvent } from './live'

class FakeSource implements LiveSource {
  readyState = 0
  onopen: (() => void) | null = null
  onerror: (() => void) | null = null
  onmessage: ((event: MessageEvent) => void) | null = null
  listeners = new Map<string, (event: MessageEvent) => void>()
  closed = 0

  addEventListener(type: string, listener: (event: MessageEvent) => void) {
    this.listeners.set(type, listener)
  }

  close() {
    this.closed++
    this.readyState = 2
  }

  open() {
    this.readyState = 1
    this.onopen?.()
  }

  fail(state: number) {
    this.readyState = state
    this.onerror?.()
  }

  emit(data: unknown, type = 'message') {
    const event = { data: typeof data === 'string' ? data : JSON.stringify(data) } as MessageEvent
    if (type === 'message')
      this.onmessage?.(event)
    else
      this.listeners.get(type)?.(event)
  }
}

function event(id: string, extra: Record<string, unknown> = {}) {
  return { eventId: id, type: 'members', ...extra }
}

describe('parseLiveEvent', () => {
  it('keeps only the event type, event ID and allowed identifiers', () => {
    expect(parseLiveEvent(JSON.stringify({ eventId: 'e1', type: 'environment', environmentId: 'env_A', relatedId: 'u1', username: 'lee', name: 'Alpha' }))).toEqual({
      eventId: 'e1',
      type: 'environment',
      environmentId: 'env_A',
      relatedId: 'u1',
    })
    expect(parseLiveEvent(JSON.stringify({ eventId: 'e2', type: 'session' }))).toEqual({ eventId: 'e2', type: 'session' })
  })

  it('rejects malformed or incomplete notifications', () => {
    for (const data of [
      undefined,
      17,
      'not json',
      '[]',
      'null',
      JSON.stringify({ eventId: 'e1' }),
      JSON.stringify({ type: 'members' }),
      JSON.stringify({ eventId: 1, type: 'members' }),
      JSON.stringify({ eventId: 'e1', type: 'members', environmentId: 5 }),
      JSON.stringify({ eventId: 'e1', type: 'members', relatedId: '' }),
    ]) {
      expect(parseLiveEvent(data)).toBeUndefined()
    }
  })
})

describe('connectEvents', () => {
  it('delivers typed notifications and ignores duplicates by event ID', () => {
    const source = new FakeSource()
    const seen: LiveEvent[] = []
    const stop = connectEvents('/api/v1/me/events', {
      onNotify: event => seen.push(event),
      onReconnect: () => {},
      onDisconnect: () => {},
    }, { create: () => source })

    source.emit(event('e1', { type: 'environment', environmentId: 'env_A' }), 'environment')
    source.emit(event('e1', { type: 'environment', environmentId: 'env_A' }), 'environment')
    source.emit(event('e2'), 'members')
    source.emit(event('e2'), 'message')
    source.emit(event('e3'), 'session')
    source.emit('not json')
    source.emit(event('e4', { type: 'future' }), 'future')

    expect(seen.map(item => item.eventId)).toEqual(['e1', 'e2', 'e3'])
    stop()
  })

  it('drops notifications for another environment or after the subscription closes', () => {
    const source = new FakeSource()
    const seen: LiveEvent[] = []
    const stop = connectEvents('/api/v1/environments/env_B/events', {
      onNotify: event => seen.push(event),
      onReconnect: () => {},
      onDisconnect: () => {},
    }, { create: () => source, environmentId: 'env_B' })

    source.emit(event('late-a', { environmentId: 'env_A' }), 'members')
    source.emit(event('match-b', { environmentId: 'env_B' }), 'members')
    source.emit(event('global-no-scope', {}), 'environment')
    stop()
    source.emit(event('after-close', { environmentId: 'env_B' }), 'members')
    source.fail(2)

    expect(seen.map(item => item.eventId)).toEqual(['match-b'])
    expect(source.closed).toBe(1)
  })

  it('reports disconnection and reconnection without renewing anything by itself', () => {
    const source = new FakeSource()
    const states: string[] = []
    let notify = 0
    const stop = connectEvents('/api/v1/me/events', {
      onNotify: () => notify++,
      onReconnect: () => states.push('reconnect'),
      onDisconnect: closed => states.push(closed ? 'closed' : 'disconnected'),
    }, { create: () => source })

    source.open()
    expect(states).toEqual([])
    source.fail(0)
    source.fail(0)
    source.open()
    source.open()
    source.fail(2)
    expect(states).toEqual(['disconnected', 'disconnected', 'reconnect', 'closed'])
    expect(notify).toBe(0)
    stop()
  })
})

describe('createLiveBus', () => {
  it('notifies subscribers synchronously and removes unsubscribed listeners', () => {
    const bus = createLiveBus()
    const received: (string | undefined)[] = []
    const unsubscribe = bus.subscribe(event => received.push(event?.eventId))
    bus.emit(event('one'))
    unsubscribe()
    bus.emit(event('two'))
    expect(received).toEqual(['one'])
  })
})
