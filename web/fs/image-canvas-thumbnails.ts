import { useEffect, useRef, useState } from 'react'

const MAX_CONCURRENT_THUMBNAILS = 4
type ThumbnailURLs = ReadonlyMap<string, string | null>

class CanvasThumbnails {
  private visible: ReadonlyMap<string, string> = new Map()
  private active = new Map<string, AbortController>()
  private urls = new Map<string, string | null>()
  private closed = false

  constructor(private update: (urls: ThumbnailURLs) => void) {}

  show(visible: ReadonlyMap<string, string>): void {
    this.visible = visible
    for (const [path, controller] of this.active) {
      if (!visible.has(path))
        controller.abort()
    }
    let removed = false
    for (const [path, url] of this.urls) {
      if (!visible.has(path)) {
        if (url)
          URL.revokeObjectURL(url)
        this.urls.delete(path)
        removed = true
      }
    }
    if (removed)
      this.update(new Map(this.urls))
    this.schedule()
  }

  dispose(): void {
    this.closed = true
    for (const controller of this.active.values())
      controller.abort()
    for (const url of this.urls.values()) {
      if (url)
        URL.revokeObjectURL(url)
    }
    this.urls.clear()
  }

  private schedule(): void {
    if (this.closed)
      return
    for (const [path, url] of this.visible) {
      if (this.active.size >= MAX_CONCURRENT_THUMBNAILS)
        break
      if (this.active.has(path) || this.urls.has(path))
        continue
      const controller = new AbortController()
      this.active.set(path, controller)
      void this.load(path, url, controller)
    }
  }

  private async load(path: string, url: string, controller: AbortController): Promise<void> {
    try {
      const response = await fetch(url, { signal: controller.signal })
      if (controller.signal.aborted)
        return
      if (response.status === 401)
        window.dispatchEvent(new Event('fs-authentication-required'))
      if (!response.ok)
        throw new Error('Thumbnail unavailable')
      const blob = await response.blob()
      if (!controller.signal.aborted)
        this.urls.set(path, URL.createObjectURL(blob))
    }
    catch {
      if (!controller.signal.aborted)
        this.urls.set(path, null)
    }
    finally {
      this.active.delete(path)
      if (!controller.signal.aborted)
        this.update(new Map(this.urls))
      this.schedule()
    }
  }
}

export function useCanvasThumbnails(visible: ReadonlyMap<string, string>): ThumbnailURLs {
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
