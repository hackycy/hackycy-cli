import type { KeyboardEvent, MouseEvent, PointerEvent } from 'react'
import type { DirectoryEntry, ImageDimensions } from '../api'
import type { CanvasCard, CanvasSize, CanvasView, Point } from '../image-canvas-layout'
import * as ContextMenu from '@radix-ui/react-context-menu'
import { Copy, Eye, FolderOpen, Image, ImageOff, List, LoaderCircle, Scan, ZoomIn, ZoomOut } from 'lucide-react'
import { useEffect, useId, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { cn } from '../../shared/lib/utils'
import { readImageDimensions } from '../api'
import { matchEntryName, parentDirectoryPath, visibleEntries } from '../explorer-state'
import { canvasPoint, fitCanvas, layoutCanvas, zoomCanvas } from '../image-canvas-layout'
import { useCanvasThumbnails } from '../image-canvas-thumbnails'
import { ContextMenuContent, ContextMenuItem } from './context-menu'
import { formatFileSize } from './file-browser'
import { IconCommand } from './icon-command'

interface ImageCanvasProps {
  entries: DirectoryEntry[]
  scopePath?: string
  query: string
  selectedPath?: string
  previewPath?: string
  onSelect: (entry?: DirectoryEntry) => void
  onOpen: (entry: DirectoryEntry, trigger: HTMLElement) => void
  onOpenInFolder?: (path: string) => void
  onCopyText: (text: string) => void
  onLocate: (entry: DirectoryEntry) => void
}

const THUMBNAIL_MIN_EDGE = 24
const MAX_INLINE_ORIGINAL_BYTES = 64 * 1024 * 1024
const MAX_INLINE_ORIGINAL_PIXELS = 50_000_000
const ZOOM_STEP = 1.11
const DRAG_THRESHOLD = 4
const DEFAULT_VIEW: CanvasView = { x: 0, y: 0, scale: 1 }

interface VisibleCard extends Point, CanvasSize {
  card: CanvasCard
}

interface MoveGesture {
  kind: 'move'
  pointer: number
  start: Point
  origin: Point
  scale: number
  card?: CanvasCard
  panOnly: boolean
  moved: boolean
}

interface PinchGesture {
  kind: 'pinch'
  pointers: [number, number]
  anchor: Point
  distance: number
  scale: number
}

function midpoint(first: Point, second: Point): Point {
  return { x: (first.x + second.x) / 2, y: (first.y + second.y) / 2 }
}

function distance(first: Point, second: Point): number {
  return Math.hypot(first.x - second.x, first.y - second.y)
}

function localPoint(element: HTMLElement, x: number, y: number): Point {
  const bounds = element.getBoundingClientRect()
  return { x: x - bounds.left, y: y - bounds.top }
}

function canvasImageSources(card: CanvasCard, screenEdge: number, pixelRatio: number): string[] {
  const { thumbnailUrl, fileUrl, size } = card.entry
  if (!card.hasDimensions || !thumbnailUrl)
    return []
  const targetEdge = Math.min(Math.max(card.width, card.height), screenEdge * pixelRatio)
  const sources = []
  if (targetEdge > 1536 && fileUrl && (size ?? Infinity) <= MAX_INLINE_ORIGINAL_BYTES && card.width * card.height <= MAX_INLINE_ORIGINAL_PIXELS)
    sources.push(fileUrl)
  if (targetEdge > 768)
    sources.push(`${thumbnailUrl}?variant=canvas-1536`)
  if (targetEdge > 320)
    sources.push(`${thumbnailUrl}?variant=canvas-768`)
  sources.push(`${thumbnailUrl}?variant=canvas`)
  return sources
}

export function ImageCanvas({ entries, scopePath, ...props }: ImageCanvasProps): React.JSX.Element {
  const images = useMemo(() => visibleEntries(entries.filter(entry => entry.kind === 'file' && entry.previewKind === 'image'), '', 'name', 'asc'), [entries])
  const [dimensions, setDimensions] = useState<Map<string, ImageDimensions>>()
  useEffect(() => {
    const controller = new AbortController()
    const paths = images.map(entry => entry.path)
    void readImageDimensions(paths, controller.signal)
      .then((result) => {
        if (!controller.signal.aborted)
          setDimensions(result)
      })
      .catch(() => {
        if (!controller.signal.aborted)
          setDimensions(new Map())
      })
    return () => controller.abort()
  }, [images])
  if (images.length === 0) {
    return (
      <div className="centered-state" role="region" aria-label="Image canvas">
        <Image className="size-7" />
        <span>{scopePath === undefined ? 'No images in this folder' : 'No images in this folder or its subfolders'}</span>
      </div>
    )
  }
  if (!dimensions) {
    return (
      <div className="centered-state" role="region" aria-label="Image canvas" aria-busy="true">
        <LoaderCircle className="size-5 animate-spin" />
        <span>Reading image dimensions</span>
      </div>
    )
  }
  return <CanvasSurface {...props} scopePath={scopePath} images={images} dimensions={dimensions} />
}

function CanvasSurface({ images, dimensions, scopePath, query, selectedPath, previewPath, onSelect, onOpen, onOpenInFolder, onCopyText, onLocate }: Omit<ImageCanvasProps, 'entries'> & {
  images: DirectoryEntry[]
  dimensions: ReadonlyMap<string, ImageDimensions>
}): React.JSX.Element {
  const surfaceRef = useRef<HTMLDivElement>(null)
  const outlineRef = useRef<HTMLCanvasElement>(null)
  const buttons = useRef(new Map<string, HTMLButtonElement>())
  const focusRequest = useRef<string | undefined>(undefined)
  const contacts = useRef(new Map<number, Point>())
  const gesture = useRef<MoveGesture | PinchGesture | undefined>(undefined)
  const spacePress = useRef<'held' | 'handled' | undefined>(undefined)
  const previousClickPath = useRef<string | undefined>(undefined)
  const doubleClickPath = useRef<string | undefined>(undefined)
  const informationId = useId()
  const [size, setSize] = useState<CanvasSize>()
  const [layout, setLayout] = useState<ReturnType<typeof layoutCanvas>>()
  const [manualPositions, setManualPositions] = useState<Map<string, Point>>(() => new Map())
  const [manualView, setManualView] = useState<CanvasView>()
  const [hoveredPath, setHoveredPath] = useState<string>()
  const [focusedPath, setFocusedPath] = useState<string>()
  const [draggedPath, setDraggedPath] = useState<string>()
  const [contextMenuPath, setContextMenuPath] = useState<string>()
  const [moving, setMoving] = useState(false)
  const view = manualView ?? layout?.view ?? DEFAULT_VIEW

  useLayoutEffect(() => {
    const surface = surfaceRef.current!
    const measure = (): void => {
      const { clientWidth: width, clientHeight: height } = surface
      if (width && height)
        setSize(previous => previous?.width === width && previous.height === height ? previous : { width, height })
    }
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(surface)
    return () => observer.disconnect()
  }, [])

  useLayoutEffect(() => {
    if (size && !layout)
      setLayout(layoutCanvas(images, dimensions, size))
  }, [dimensions, images, layout, size])

  useEffect(() => {
    const surface = surfaceRef.current!
    const keyDown = (event: globalThis.KeyboardEvent): void => {
      if (event.key !== ' ' || event.defaultPrevented || event.isComposing || event.altKey || event.ctrlKey || event.metaKey)
        return
      const { target } = event
      if (!(target instanceof HTMLElement) || target.isContentEditable || target.closest('input, textarea, select, [role="textbox"], [role="menu"], [role="dialog"], [role="alertdialog"]'))
        return
      if (surface.contains(target) || spacePress.current === 'handled') {
        event.preventDefault()
        spacePress.current = 'handled'
      }
      else {
        spacePress.current = 'held'
      }
    }
    const releaseSpace = (): void => {
      spacePress.current = undefined
    }
    const keyUp = (event: globalThis.KeyboardEvent): void => {
      if (event.key !== ' ')
        return
      // A focused toolbar button can activate on keyup after a Space drag.
      if (spacePress.current === 'handled')
        event.preventDefault()
      releaseSpace()
    }
    window.addEventListener('keydown', keyDown)
    window.addEventListener('keyup', keyUp)
    window.addEventListener('blur', releaseSpace)
    return () => {
      window.removeEventListener('keydown', keyDown)
      window.removeEventListener('keyup', keyUp)
      window.removeEventListener('blur', releaseSpace)
    }
  }, [])

  useEffect(() => {
    const surface = surfaceRef.current!
    const initial = layout?.view ?? DEFAULT_VIEW
    const wheel = (event: WheelEvent): void => {
      event.preventDefault()
      if (event.deltaY === 0)
        return
      const point = localPoint(surface, event.clientX, event.clientY)
      const factor = event.deltaY < 0 ? ZOOM_STEP : 1 / ZOOM_STEP
      setManualView((current) => {
        const camera = current ?? initial
        return zoomCanvas(canvasPoint(point, camera), point, camera.scale * factor)
      })
    }
    surface.addEventListener('wheel', wheel, { passive: false })
    return () => surface.removeEventListener('wheel', wheel)
  }, [layout?.view])

  const cards = useMemo(() => {
    const matches = matchEntryName(query)
    return (layout?.cards ?? [])
      .filter(card => matches(card.entry))
      .map(card => manualPositions.has(card.entry.path) ? { ...card, ...manualPositions.get(card.entry.path)! } : card)
  }, [layout, manualPositions, query])
  const byPath = useMemo(() => new Map(cards.map(card => [card.entry.path, card])), [cards])
  const contextMenuEntry = byPath.get(contextMenuPath ?? '')?.entry
  const selected = byPath.get(selectedPath ?? '')
  const focused = byPath.get(focusedPath ?? '')
  const active = focused ?? selected
  const annotated = draggedPath ?? (hoveredPath && byPath.has(hoveredPath) ? hoveredPath : active?.entry.path)
  const pixelRatio = window.devicePixelRatio || 1
  const viewport = useMemo(() => {
    const mounted: VisibleCard[] = []
    const outlines: VisibleCard[] = []
    const thumbnails = new Map<string, string[]>()
    let information: VisibleCard | undefined
    if (!size)
      return { mounted, outlines, thumbnails, information }
    for (const card of cards) {
      const { path } = card.entry
      const x = card.x * view.scale + view.x
      const y = card.y * view.scale + view.y
      const width = card.width * view.scale
      const height = card.height * view.scale
      const visible = x < size.width && y < size.height && x + width > 0 && y + height > 0
      const retained = path === draggedPath || path === focusedPath || path === previewPath || path === contextMenuPath
      if (!visible && !retained)
        continue
      const position = { card, x, y, width, height }
      const screenEdge = Math.max(width, height)
      const tiny = screenEdge < THUMBNAIL_MIN_EDGE
      if (tiny && !retained && path !== annotated && path !== selectedPath)
        outlines.push(position)
      else
        mounted.push(position)
      if (visible && !tiny) {
        const sources = canvasImageSources(card, screenEdge, pixelRatio)
        if (sources.length)
          thumbnails.set(path, sources)
      }
      if (path === annotated && visible)
        information = position
    }
    return { mounted, outlines, thumbnails, information }
  }, [annotated, cards, contextMenuPath, draggedPath, focusedPath, pixelRatio, previewPath, selectedPath, size, view])
  const thumbnails = useCanvasThumbnails(viewport.thumbnails)

  useLayoutEffect(() => {
    const path = focusRequest.current
    if (!path || contextMenuEntry)
      return
    const button = buttons.current.get(path)
    if (button) {
      focusRequest.current = undefined
      button.focus({ preventScroll: true })
    }
  }, [contextMenuEntry, viewport.mounted])

  useLayoutEffect(() => {
    const canvas = outlineRef.current
    if (!canvas || !size)
      return
    const pixelRatio = Math.min(2, window.devicePixelRatio || 1)
    const width = Math.ceil(size.width * pixelRatio)
    const height = Math.ceil(size.height * pixelRatio)
    if (canvas.width !== width || canvas.height !== height) {
      canvas.width = width
      canvas.height = height
    }
    const context = canvas.getContext('2d')
    if (!context)
      return
    context.setTransform(pixelRatio, 0, 0, pixelRatio, 0, 0)
    context.clearRect(0, 0, size.width, size.height)
    context.beginPath()
    for (const outline of viewport.outlines)
      context.rect(outline.x, outline.y, outline.width, outline.height)
    context.lineWidth = 1
    context.strokeStyle = '#777'
    context.stroke()
  }, [size, viewport.outlines])

  const hitCard = (target: EventTarget, point: Point): CanvasCard | undefined => {
    const path = target instanceof Element ? target.closest<HTMLElement>('[data-image-path]')?.dataset.imagePath : undefined
    if (path !== undefined)
      return byPath.get(path)
    return viewport.outlines.findLast(({ x, y, width, height }) => point.x >= x && point.x <= x + width && point.y >= y && point.y <= y + height)?.card
  }

  const openContextMenu = (event: MouseEvent<HTMLDivElement>): void => {
    const { clientX, clientY, currentTarget, target } = event
    const hitTarget = target === currentTarget ? document.elementFromPoint(clientX, clientY) ?? target : target
    const entry = hitCard(hitTarget, localPoint(currentTarget, clientX, clientY))?.entry
    focusRequest.current = entry?.path
    setContextMenuPath(entry?.path)
    if (entry) {
      setFocusedPath(undefined)
      onSelect(entry)
    }
    else {
      event.preventDefault()
    }
  }

  const moveCard = (path: string, point: Point): void => {
    setManualPositions(current => new Map(current).set(path, point))
  }

  const pointerDown = (event: PointerEvent<HTMLDivElement>): void => {
    if (event.button !== 0 || contacts.current.size >= 2 || (contacts.current.size > 0 && event.pointerType !== 'touch'))
      return
    event.preventDefault()
    const surface = event.currentTarget
    const point = localPoint(surface, event.clientX, event.clientY)
    surface.setPointerCapture(event.pointerId)
    contacts.current.set(event.pointerId, point)
    if (contacts.current.size === 2) {
      const first = contacts.current.entries().next().value!
      gesture.current = {
        kind: 'pinch',
        pointers: [first[0], event.pointerId],
        anchor: canvasPoint(midpoint(first[1], point), view),
        distance: Math.max(1, distance(first[1], point)),
        scale: view.scale,
      }
      previousClickPath.current = undefined
      doubleClickPath.current = undefined
      setDraggedPath(undefined)
      setHoveredPath(undefined)
      setMoving(true)
      return
    }
    const panOnly = event.pointerType !== 'touch' && spacePress.current !== undefined
    if (panOnly)
      spacePress.current = 'handled'
    const card = panOnly ? undefined : hitCard(event.target, point)
    gesture.current = { kind: 'move', pointer: event.pointerId, start: point, origin: card ?? view, card, scale: view.scale, panOnly, moved: false }
    setDraggedPath(card?.entry.path)
    setHoveredPath(undefined)
  }

  const pointerMove = (event: PointerEvent<HTMLDivElement>): void => {
    const point = localPoint(event.currentTarget, event.clientX, event.clientY)
    const current = gesture.current
    if (!current || !contacts.current.has(event.pointerId)) {
      if (event.pointerType === 'mouse')
        setHoveredPath(hitCard(event.target, point)?.entry.path)
      return
    }
    contacts.current.set(event.pointerId, point)
    if (current.kind === 'pinch') {
      const first = contacts.current.get(current.pointers[0])!
      const second = contacts.current.get(current.pointers[1])!
      setManualView(zoomCanvas(current.anchor, midpoint(first, second), current.scale * distance(first, second) / current.distance))
      return
    }
    const dx = point.x - current.start.x
    const dy = point.y - current.start.y
    if (!current.moved && Math.hypot(dx, dy) < DRAG_THRESHOLD)
      return
    current.moved = true
    setMoving(true)
    if (current.card)
      moveCard(current.card.entry.path, { x: current.origin.x + dx / current.scale, y: current.origin.y + dy / current.scale })
    else
      setManualView({ x: current.origin.x + dx, y: current.origin.y + dy, scale: current.scale })
  }

  const finishPointer = (event: PointerEvent<HTMLDivElement>, cancelled: boolean): void => {
    if (!contacts.current.delete(event.pointerId))
      return
    const current = gesture.current
    const remaining = contacts.current.entries().next().value
    if (current?.kind === 'pinch' && remaining) {
      gesture.current = { kind: 'move', pointer: remaining[0], start: remaining[1], origin: view, scale: view.scale, panOnly: false, moved: true }
      return
    }
    gesture.current = undefined
    setMoving(false)
    setDraggedPath(undefined)
    if (cancelled || current?.kind !== 'move' || current.pointer !== event.pointerId || current.moved || current.panOnly) {
      previousClickPath.current = undefined
      doubleClickPath.current = undefined
      return
    }
    const card = current.card
    const path = card?.entry.path
    doubleClickPath.current = path === previousClickPath.current ? path : undefined
    previousClickPath.current = path
    onSelect(card?.entry)
    if (card) {
      const button = buttons.current.get(card.entry.path)
      if (button)
        button.focus({ preventScroll: true })
      else
        focusRequest.current = card.entry.path
    }
    else {
      setFocusedPath(undefined)
      event.currentTarget.focus({ preventScroll: true })
    }
  }

  const fit = (): void => {
    if (size)
      setManualView(fitCanvas(cards, size))
  }

  const zoom = (factor: number): void => {
    if (!size)
      return
    const center = { x: size.width / 2, y: size.height / 2 }
    setManualView(zoomCanvas(canvasPoint(center, view), center, view.scale * factor))
  }

  const keyboard = (event: KeyboardEvent<HTMLDivElement>): void => {
    const card = event.target instanceof HTMLElement && byPath.get(event.target.dataset.imagePath ?? '')
    const offsets: Record<string, Point> = {
      ArrowUp: { x: 0, y: -1 },
      ArrowDown: { x: 0, y: 1 },
      ArrowLeft: { x: -1, y: 0 },
      ArrowRight: { x: 1, y: 0 },
    }
    const offset = offsets[event.key]
    if (offset) {
      event.preventDefault()
      if (event.shiftKey && card)
        moveCard(card.entry.path, { x: card.x + offset.x * 40 / view.scale, y: card.y + offset.y * 40 / view.scale })
      else
        setManualView({ x: view.x - offset.x * 56, y: view.y - offset.y * 56, scale: view.scale })
    }
    else if (event.key === '+' || event.key === '-') {
      event.preventDefault()
      zoom(event.key === '+' ? ZOOM_STEP : 1 / ZOOM_STEP)
    }
    else if (event.key === '0') {
      event.preventDefault()
      fit()
    }
  }

  const noMatches = layout && cards.length === 0
  const information = viewport.information
  const subfolder = (path: string): string => scopePath === undefined ? '' : parentDirectoryPath(scopePath ? path.slice(scopePath.length + 1) : path)
  const informationFolder = information && subfolder(information.card.entry.path)
  return (
    <section className="image-canvas" aria-label="Image canvas">
      <div role="toolbar" aria-label="Canvas controls" className="canvas-toolbar">
        <IconCommand label="Zoom out" icon={<ZoomOut />} disabled={!!noMatches} onClick={() => zoom(1 / ZOOM_STEP)} />
        <span className="canvas-scale">{view.scale >= 0.01 ? `${Math.round(view.scale * 100)}%` : `${(view.scale * 100).toFixed(1)}%`}</span>
        <IconCommand label="Zoom in" icon={<ZoomIn />} disabled={!!noMatches} onClick={() => zoom(ZOOM_STEP)} />
        <IconCommand label="Fit content" icon={<Scan />} disabled={!!noMatches} onClick={fit} />
        <span className="canvas-image-count">{`${cards.length} ${cards.length === 1 ? 'image' : 'images'}`}</span>
        <IconCommand label="View original" icon={<Eye />} disabled={!active} onClick={event => active && onOpen(active.entry, event.currentTarget)} />
        <IconCommand label="Locate in list" icon={<List />} disabled={!active} onClick={() => active && onLocate(active.entry)} />
      </div>
      <ContextMenu.Root open={contextMenuEntry !== undefined} modal={false} onOpenChange={open => !open && setContextMenuPath(undefined)}>
        <ContextMenu.Trigger asChild onContextMenu={openContextMenu}>
          <div
            ref={surfaceRef}
            className={cn('canvas-surface', moving && 'canvas-moving')}
            tabIndex={0}
            aria-label="Canvas viewport"
            style={{ backgroundPosition: `${view.x % 20}px ${view.y % 20}px` }}
            onPointerDown={pointerDown}
            onPointerMove={pointerMove}
            onPointerUp={event => finishPointer(event, false)}
            onPointerCancel={event => finishPointer(event, true)}
            onLostPointerCapture={event => finishPointer(event, true)}
            onPointerLeave={() => setHoveredPath(undefined)}
            onKeyDown={keyboard}
            onDoubleClick={(event) => {
              const target = document.elementFromPoint(event.clientX, event.clientY) ?? event.target
              const card = hitCard(target, localPoint(event.currentTarget, event.clientX, event.clientY))
              if (card && card.entry.path === doubleClickPath.current)
                onOpen(card.entry, buttons.current.get(card.entry.path) ?? event.currentTarget)
            }}
          >
            <canvas ref={outlineRef} className="canvas-outlines" aria-hidden="true" />
            {noMatches && (
              <div className="centered-state">
                <Image className="size-7" />
                <span>No images match your search</span>
              </div>
            )}
            {viewport.mounted.map(({ card, x, y, width, height }) => {
              const { path, name, thumbnailUrl } = card.entry
              const folder = subfolder(path)
              const url = thumbnails.get(path)
              const tiny = Math.max(width, height) < THUMBNAIL_MIN_EDGE
              const unavailable = !card.hasDimensions || !thumbnailUrl || url === null
              return (
                <button
                  key={path}
                  type="button"
                  ref={(button) => {
                    if (button)
                      buttons.current.set(path, button)
                    else
                      buttons.current.delete(path)
                  }}
                  className={cn('canvas-card', tiny && 'canvas-card-tiny', (path === annotated || path === selectedPath || path === focusedPath) && 'canvas-card-highlight', path === draggedPath && 'canvas-card-dragged')}
                  style={{ left: x, top: y, width, height }}
                  data-image-path={path}
                  aria-label={folder ? `${name} in ${folder}` : name}
                  aria-pressed={path === selectedPath}
                  aria-describedby={information?.card === card ? informationId : undefined}
                  onFocus={() => setFocusedPath(path)}
                  onBlur={(event) => {
                    if (previewPath === path || (event.relatedTarget instanceof Element && event.relatedTarget.closest('.canvas-toolbar')))
                      return
                    setFocusedPath(current => current === path ? undefined : current)
                  }}
                  onClick={(event) => {
                    if (event.detail === 0)
                      onOpen(card.entry, event.currentTarget)
                  }}
                >
                  {!tiny && url && <img src={url} alt="" draggable={false} decoding="async" />}
                  {!tiny && unavailable && <ImageOff className="canvas-placeholder" aria-label="Thumbnail unavailable" />}
                </button>
              )
            })}
            {information && size && (
              <div
                id={informationId}
                className={cn('canvas-information', information.y >= (informationFolder ? 57 : 42) && 'canvas-information-above')}
                style={{ left: Math.max(0, Math.min(information.x, size.width - Math.min(240, size.width))), top: Math.max(0, information.y), maxWidth: Math.min(240, size.width) }}
              >
                <strong title={information.card.entry.name}>{information.card.entry.name}</strong>
                {informationFolder && <span className="truncate" title={informationFolder}>{informationFolder}</span>}
                <span>
                  {information.card.hasDimensions ? `${information.card.width} × ${information.card.height} px` : 'Dimensions unavailable'}
                  {' '}
                  ·
                  {' '}
                  {formatFileSize(information.card.entry.size)}
                </span>
              </div>
            )}
          </div>
        </ContextMenu.Trigger>
        {contextMenuEntry && (
          <ContextMenuContent
            aria-label={`Actions for ${contextMenuEntry.path}`}
            onInteractOutside={() => { focusRequest.current = undefined }}
            onCloseAutoFocus={event => event.preventDefault()}
          >
            <ContextMenuItem
              icon={<Eye />}
              label="Open"
              onSelect={() => {
                const trigger = buttons.current.get(contextMenuEntry.path) ?? surfaceRef.current
                focusRequest.current = undefined
                if (trigger)
                  onOpen(contextMenuEntry, trigger)
              }}
            />
            {onOpenInFolder && (
              <ContextMenuItem icon={<FolderOpen />} label="Open in folder" onSelect={() => onOpenInFolder(contextMenuEntry.path)} />
            )}
            <ContextMenuItem icon={<Copy />} label="Copy filename" onSelect={() => onCopyText(contextMenuEntry.name)} />
            <ContextMenuItem icon={<Copy />} label="Copy relative path" onSelect={() => onCopyText(contextMenuEntry.path)} />
          </ContextMenuContent>
        )}
      </ContextMenu.Root>
    </section>
  )
}
