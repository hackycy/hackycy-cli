import type { OverlayRenderProps } from 'react-photo-view/dist/types'
import { RefreshCcw, RotateCcw, RotateCw, X, ZoomIn, ZoomOut } from 'lucide-react'
import { PhotoSlider } from 'react-photo-view'

export function ImageViewer({ path, src, open, onClose, focusOnOpen = false }: {
  path: string
  src: string
  open: boolean
  onClose: () => void
  focusOnOpen?: boolean
}): React.JSX.Element {
  return (
    <PhotoSlider
      images={[{ key: path, src }]}
      visible={open}
      loop={false}
      onClose={() => onClose()}
      toolbarRender={props => <ImageViewerToolbar {...props} focusOnOpen={focusOnOpen} />}
    />
  )
}

function ImageViewerToolbar({ scale, rotate, onScale, onRotate, onClose, focusOnOpen }: OverlayRenderProps & { focusOnOpen: boolean }): React.JSX.Element {
  const tools = [
    { label: 'Zoom out', icon: <ZoomOut />, action: () => onScale(scale - 0.5) },
    { label: 'Zoom in', icon: <ZoomIn />, action: () => onScale(scale + 0.5) },
    { label: 'Rotate left', icon: <RotateCcw />, action: () => onRotate(rotate - 90) },
    { label: 'Rotate right', icon: <RotateCw />, action: () => onRotate(rotate + 90) },
    {
      label: 'Reset image',
      icon: <RefreshCcw />,
      action: () => {
        onScale(1)
        onRotate(0)
      },
    },
    { label: 'Close image preview', icon: <X />, action: () => onClose(), autoFocus: focusOnOpen },
  ]
  return (
    <div role="toolbar" aria-label="Image preview controls" className="image-viewer-toolbar">
      {tools.map(tool => (
        <button key={tool.label} type="button" className="image-viewer-tool" title={tool.label} aria-label={tool.label} autoFocus={tool.autoFocus} onClick={tool.action}>
          {tool.icon}
        </button>
      ))}
    </div>
  )
}
