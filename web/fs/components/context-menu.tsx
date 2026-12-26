import * as ContextMenu from '@radix-ui/react-context-menu'
import { cn } from '../../shared/lib/utils'

export function ContextMenuContent({ className, ...props }: React.ComponentProps<typeof ContextMenu.Content>): React.JSX.Element {
  return (
    <ContextMenu.Portal>
      <ContextMenu.Content {...props} className={cn('menu-content', className)} />
    </ContextMenu.Portal>
  )
}

export function ContextMenuItem({ icon, label, destructive = false, disabled = false, onSelect }: {
  icon: React.ReactElement
  label: string
  destructive?: boolean
  disabled?: boolean
  onSelect: () => void
}): React.JSX.Element {
  return (
    <ContextMenu.Item className={cn('menu-item', destructive && 'destructive')} disabled={disabled} onSelect={onSelect}>
      {icon}
      <span>{label}</span>
    </ContextMenu.Item>
  )
}
