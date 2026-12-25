import { useEffect, useRef, useState } from 'react'

const MAX_CONCURRENT_THUMBNAILS = 4
export type CanvasImageSources = ReadonlyMap<string, readonly string[]>
type ThumbnailURLs = ReadonlyMap<string, string | null>

interface LoadedImage {
  source: string
  objectURL: string
}

interface ImageRequest {
  source: string
  controller: AbortController
}

class CanvasThumbnails {
  private visible: CanvasImageSources = new Map()
  private active = new Map<string, ImageRequest>()
  private loaded = new Map<string, LoadedImage>()
  private failed = new Map<string, Set<string>>()
  private closed = false

  constructor(private update: (urls: ThumbnailURLs) => void) {}

  show(visible: CanvasImageSources): void {
    this.visible = visible
    for (const [path, request] of this.active) {
      const sources = visible.get(path)
      if (!sources?.includes(request.source) || this.loaded.get(path)?.source === this.preferredSource(path))
        request.controller.abort()
    }
    let removed = false
    for (const [path, image] of this.loaded) {
      if (!visible.has(path)) {
        URL.revokeObjectURL(image.objectURL)
        this.loaded.delete(path)
        removed = true
      }
    }
    for (const path of this.failed.keys()) {
      if (!visible.has(path)) {
        this.failed.delete(path)
        removed = true
      }
    }
    if (removed)
      this.publish()
    this.schedule()
  }

  dispose(): void {
    this.closed = true
    for (const request of this.active.values())
      request.controller.abort()
    for (const image of this.loaded.values())
      URL.revokeObjectURL(image.objectURL)
    this.loaded.clear()
    this.failed.clear()
  }

  private preferredSource(path: string): string | undefined {
    const failed = this.failed.get(path)
    return this.visible.get(path)?.find(source => !failed?.has(source))
  }

  private publish(): void {
    const urls = new Map<string, string | null>()
    for (const [path, image] of this.loaded)
      urls.set(path, image.objectURL)
    for (const path of this.failed.keys()) {
      if (!urls.has(path) && !this.preferredSource(path))
        urls.set(path, null)
    }
    this.update(urls)
  }

  private schedule(): void {
    if (this.closed)
      return
    for (const path of this.visible.keys()) {
      if (this.active.size >= MAX_CONCURRENT_THUMBNAILS)
        break
      if (this.active.has(path))
        continue
      const source = this.preferredSource(path)
      if (!source || source === this.loaded.get(path)?.source)
        continue
      const request = { source, controller: new AbortController() }
      this.active.set(path, request)
      void this.load(path, request)
    }
  }

  private async load(path: string, { source, controller: { signal } }: ImageRequest): Promise<void> {
    let objectURL: string | undefined
    try {
      const response = await fetch(source, { signal })
      if (signal.aborted)
        return
      if (response.status === 401)
        window.dispatchEvent(new Event('fs-authentication-required'))
      if (!response.ok)
        throw new Error('Canvas image unavailable')
      const blob = await response.blob()
      if (signal.aborted)
        return
      objectURL = URL.createObjectURL(blob)
      await decodeCanvasImage(objectURL, signal)
      if (signal.aborted)
        return
      const previous = this.loaded.get(path)
      this.loaded.set(path, { source, objectURL })
      objectURL = undefined
      this.publish()
      if (previous)
        URL.revokeObjectURL(previous.objectURL)
    }
    catch {
      if (!signal.aborted) {
        const failed = this.failed.get(path) ?? new Set<string>()
        failed.add(source)
        this.failed.set(path, failed)
        this.publish()
      }
    }
    finally {
      if (objectURL)
        URL.revokeObjectURL(objectURL)
      this.active.delete(path)
      this.schedule()
    }
  }
}

async function decodeCanvasImage(url: string, signal: AbortSignal): Promise<void> {
  const image = new Image()
  const cancel = (): void => image.removeAttribute('src')
  signal.addEventListener('abort', cancel, { once: true })
  try {
    image.src = url
    await image.decode()
  }
  finally {
    signal.removeEventListener('abort', cancel)
  }
}

export function useCanvasThumbnails(visible: CanvasImageSources): ThumbnailURLs {
  const [urls, setURLs] = useState<ThumbnailURLs>(() => new Map())
  const loader = useRef<CanvasThumbnails>(null)
  useEffect(() => {
    const thumbnails = new CanvasThumbnails(setURLs)
    loader.current = thumbnails
    return () => thumbnails.dispose()
  }, [])
  useEffect(() => {
    loader.current?.show(visible)
  }, [visible])
  return urls
}
