export type Theme = 'dark' | 'light'

// index.html reads the same key before the first paint.
const key = 'placard.theme'

/** Dark unless this browser asked for light. */
export const currentTheme = (): Theme => (globalThis.document?.documentElement.dataset.theme === 'light' ? 'light' : 'dark')

/** The bar of the browser follows the header. */
export function paintBrowserBar() {
  const colour = getComputedStyle(document.documentElement).getPropertyValue('--color-surface').trim()
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', colour)
}

export function setTheme(theme: Theme) {
  if (theme === 'light') document.documentElement.dataset.theme = 'light'
  else delete document.documentElement.dataset.theme
  localStorage.setItem(key, theme)
  paintBrowserBar()
}
