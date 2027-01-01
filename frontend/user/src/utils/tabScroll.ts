/**
 * Scroll a `[data-scroll]` `.yunyou-tabs` rail horizontally just enough to reveal
 * a newly focused `.yunyou-tab`, keeping 4px inline breathing room and never
 * moving the outer page scroll position.
 */
export function scrollTabIntoViewOnFocus(event: FocusEvent): void {
  const container = event.currentTarget
  if (!(container instanceof HTMLElement)) return
  const target = event.target instanceof HTMLElement ? event.target.closest('.yunyou-tab') : null
  if (!(target instanceof HTMLElement) || !container.contains(target)) return

  const pad = 4
  const cRect = container.getBoundingClientRect()
  const tRect = target.getBoundingClientRect()
  const innerLeft = cRect.left + container.clientLeft
  const innerRight = innerLeft + container.clientWidth
  if (tRect.left < innerLeft + pad) {
    container.scrollLeft -= innerLeft + pad - tRect.left
  } else if (tRect.right > innerRight - pad) {
    container.scrollLeft += tRect.right - (innerRight - pad)
  }
}
