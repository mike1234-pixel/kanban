import { useId } from 'react'
import styles from './SearchBox.module.css'

type SearchBoxProps = { query: string; onChange: (query: string) => void; noMatches: boolean }

const SearchBox = ({ query, onChange, noMatches }: SearchBoxProps) => {
  const id = useId()
  return (
    <div className={styles.searchBox}>
      <label htmlFor={id} className={styles.visuallyHidden}>Search tasks</label>
      <input
        id={id}
        className={styles.searchInput}
        type="search"
        placeholder="Search tasks"
        value={query}
        onChange={(event) => onChange(event.target.value)}
        onKeyDown={(event) => {
          if (event.key === 'Escape') onChange('')
        }}
      />
      <span className={styles.visuallyHidden} aria-live="polite">{noMatches ? 'No matching tasks' : ''}</span>
    </div>
  )
}

export default SearchBox
