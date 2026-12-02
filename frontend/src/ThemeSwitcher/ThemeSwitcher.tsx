import { useState } from 'react'
import { applyTheme, readTheme, saveTheme, type Theme } from '../theme'
import styles from './ThemeSwitcher.module.css'

const options: { value: Theme; label: string }[] = [
  { value: 'system', label: 'System' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
]

const ThemeSwitcher = () => {
  const [theme, setTheme] = useState<Theme>(readTheme)

  const choose = (next: Theme) => {
    setTheme(next)
    applyTheme(next)
    saveTheme(next)
  }

  return (
    <div className={styles.switcher} role="group" aria-label="Theme">
      {options.map((option) => (
        <button
          key={option.value}
          type="button"
          className={styles.option}
          aria-pressed={theme === option.value}
          onClick={() => choose(option.value)}
        >
          {option.label}
        </button>
      ))}
    </div>
  )
}

export default ThemeSwitcher
