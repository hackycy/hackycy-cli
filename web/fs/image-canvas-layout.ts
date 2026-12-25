import type { DirectoryEntry, ImageDimensions } from './api'

export interface Point {
  x: number
  y: number
}

export interface CanvasView extends Point {
  scale: number
}

export interface CanvasSize {
  width: number
  height: number
}

export interface CanvasCard extends CanvasSize, Point {
  entry: DirectoryEntry
  hasDimensions: boolean
}

const CARD_GAP = 160
const INITIAL_IMAGES = 12
const VIEW_PADDING = 32

export function fitCanvas(cards: CanvasCard[], viewport: CanvasSize): CanvasView {
  if (!cards.length)
    return { x: 0, y: 0, scale: 1 }
  let left = Infinity
  let top = Infinity
  let right = -Infinity
  let bottom = -Infinity
  for (const { x, y, width, height } of cards) {
    left = Math.min(left, x)
    top = Math.min(top, y)
    right = Math.max(right, x + width)
    bottom = Math.max(bottom, y + height)
  }
  const scale = Math.min(1, Math.max(1, viewport.width - 2 * VIEW_PADDING) / (right - left), Math.max(1, viewport.height - 2 * VIEW_PADDING) / (bottom - top))
  return {
    x: (viewport.width - (left + right) * scale) / 2,
    y: (viewport.height - (top + bottom) * scale) / 2,
    scale,
  }
}

function placeCards(cards: CanvasCard[], columns: number): CanvasCard[] {
  let x = 0
  let y = 0
  let rowHeight = 0
  return cards.map((card, index) => {
    if (index > 0 && index % columns === 0) {
      x = 0
      y += rowHeight + CARD_GAP
      rowHeight = 0
    }
    const placed = { ...card, x, y }
    x += card.width + CARD_GAP
    rowHeight = Math.max(rowHeight, card.height)
    return placed
  })
}

export function layoutCanvas(entries: DirectoryEntry[], dimensions: ReadonlyMap<string, ImageDimensions>, viewport: CanvasSize): { cards: CanvasCard[], view: CanvasView } {
  const cards = entries.map((entry) => {
    const size = dimensions.get(entry.path)
    return { entry, hasDimensions: size !== undefined, width: size?.width ?? 320, height: size?.height ?? 240, x: 0, y: 0 }
  })
  const firstImages = cards.slice(0, INITIAL_IMAGES)
  let columns = 1
  let view = fitCanvas(placeCards(firstImages, columns), viewport)
  for (let candidate = 2; candidate <= firstImages.length; candidate++) {
    const proposed = fitCanvas(placeCards(firstImages, candidate), viewport)
    if (proposed.scale > view.scale) {
      columns = candidate
      view = proposed
    }
  }
  return { cards: placeCards(cards, columns), view }
}

export function canvasPoint(point: Point, view: CanvasView): Point {
  return { x: (point.x - view.x) / view.scale, y: (point.y - view.y) / view.scale }
}

export function zoomCanvas(anchor: Point, position: Point, scale: number): CanvasView {
  const bounded = Math.max(Number.EPSILON, Math.min(8, scale))
  return { x: position.x - anchor.x * bounded, y: position.y - anchor.y * bounded, scale: bounded }
}
