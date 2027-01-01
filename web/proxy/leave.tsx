import type { RefObject } from 'react'
import { useEffect, useRef, useState } from 'react'
import { Button } from '../shared/components/ui/button'
import { ScrollArea } from '../shared/components/ui/scroll-area'

// Keep drafts local to the current document. A new tab can follow a link
// without abandoning this form. Reload and close use the native prompt.
export default function LeavePrompt({ form, origin, dirty }: { form: RefObject<HTMLFormElement | null>, origin: string, dirty: boolean }) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [destination, setDestination] = useState('')
  const target = useRef<HTMLElement | null>(null)
  const leaving = useRef(false)

  useEffect(() => {
    if (!dirty)
      return
    function beforeUnload(event: BeforeUnloadEvent) {
      if (!leaving.current)
        event.preventDefault()
    }
    function follow(event: MouseEvent) {
      if (leaving.current || event.defaultPrevented || !(event.target instanceof Element))
        return
      const next = event.target.closest<HTMLElement>('a[href], [data-destination]')
      if (!next || (next instanceof HTMLAnchorElement && (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || next.target === '_blank')))
        return
      event.preventDefault()
      event.stopPropagation()
      target.current = next
      setDestination(next.dataset.destination ?? next.textContent ?? '')
      dialog.current?.showModal()
    }
    window.addEventListener('beforeunload', beforeUnload)
    document.addEventListener('click', follow, true)
    return () => {
      window.removeEventListener('beforeunload', beforeUnload)
      document.removeEventListener('click', follow, true)
    }
  }, [dirty])

  function discard() {
    leaving.current = true
    dialog.current?.close()
    target.current?.click()
  }

  return (
    <dialog ref={dialog} aria-labelledby="leaveTitle" className="m-auto max-h-[95dvh] w-[min(26rem,90vw)] overflow-hidden rounded-xl bg-white p-5 text-zinc-950 shadow-xl backdrop:bg-black/40 dark:bg-zinc-900 dark:text-zinc-50">
      <h2 id="leaveTitle" className="font-semibold">放弃未保存的修改？</h2>
      <ScrollArea className="my-4" viewportClassName="max-h-[min(50dvh,calc(95dvh-11rem))]">
        <p className="pr-3 text-sm leading-6 wrap-anywhere">
          从「
          {origin}
          」前往「
          {destination}
          」将丢失本页输入。
        </p>
      </ScrollArea>
      <div className="flex flex-wrap gap-2">
        <Button
          id="stay"
          onClick={() => {
            dialog.current?.close()
            form.current?.querySelector('input')?.focus()
          }}
        >
          留在原页
        </Button>
        <Button id="discard" variant="default" onClick={discard}>放弃并离开</Button>
      </div>
    </dialog>
  )
}
