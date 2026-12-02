// The user's theme choice. 'system' follows the OS (prefers-color-scheme).
export type Theme = 'system' | 'light' | 'dark'

const STORAGE_KEY = 'theme'

// localStorage can throw (e.g. blocked storage in private mode), so fall back to 'system'.
export const readTheme = (): Theme => {
  try {
    const stored = localStorage.getItem(STORAGE_KEY)
    return stored === 'light' || stored === 'dark' ? stored : 'system'
  } catch {
    return 'system'
  }
}

// Light/Dark set data-theme on <html>; System removes it so the CSS media query decides.
export const applyTheme = (theme: Theme) => {
  const root = document.documentElement
  if (theme === 'system') root.removeAttribute('data-theme')
  else root.setAttribute('data-theme', theme)
}

export const saveTheme = (theme: Theme) => {
  try {
    if (theme === 'system') localStorage.removeItem(STORAGE_KEY)
    else localStorage.setItem(STORAGE_KEY, theme)
  } catch {
    // Storage unavailable: the choice still applies for this page load.
  }
}
