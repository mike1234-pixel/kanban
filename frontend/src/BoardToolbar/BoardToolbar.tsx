import Icon from '../Icon'
import SearchBox from '../SearchBox'
import styles from './BoardToolbar.module.css'

type BoardToolbarProps = {
  cardCount: number
  matchCount: number
  query: string
  onQueryChange: (query: string) => void
  onAddColumn: () => void
}

const BoardToolbar = ({ cardCount, matchCount, query, onQueryChange, onAddColumn }: BoardToolbarProps) => (
  <div className={styles.boardToolbar}>
    <div className={styles.viewTabs}>
      <button className={styles.viewTabActive} type="button"><Icon>▥</Icon> Board</button>
      <button className={styles.viewTab} type="button" title="List view coming soon"><Icon>☷</Icon> List</button>
    </div>
    <div className={styles.toolbarRight}>
      <SearchBox query={query} onChange={onQueryChange} noMatches={query.trim() !== '' && matchCount === 0} />
      <span className={styles.taskCount}>
        {query.trim() ? `${matchCount} of ` : ''}{cardCount} {cardCount === 1 ? 'task' : 'tasks'}
      </span>
      <span className={styles.toolbarDivider} />
      <button className={styles.filterButton} type="button" title="Filters"><Icon>☷</Icon><span>Filter</span></button>
      <button className={styles.addColumnButton} type="button" onClick={onAddColumn}><span>＋</span> Add column</button>
    </div>
  </div>
)

export default BoardToolbar
