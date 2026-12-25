import type { MouseEventHandler, ReactElement } from 'react'
import { Button } from '../../shared/components/ui/button'
import { Tooltip } from '../../shared/components/ui/tooltip'
import { cn } from '../../shared/lib/utils'

export function IconCommand({ icon, label, disabled, destructive = false, pressed, className, onClick }: {
  icon: ReactElement
  label: string
  disabled?: boolean
  destructive?: boolean
  pressed?: boolean
  className?: string
  onClick: MouseEventHandler<HTMLButtonElement>
}): React.JSX.Element {
  return (
    <Tooltip label={label}>
      <Button aria-label={label} aria-pressed={pressed} className={cn('command-button', destructive && 'destructive', pressed && 'active', className)} size="icon" variant="ghost" disabled={disabled} onClick={onClick}>{icon}</Button>
    </Tooltip>
  )
}
