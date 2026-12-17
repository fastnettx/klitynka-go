import { Component } from 'react'
import { isChunkLoadError, reloadOnceForNewVersion } from '../../utils/chunkReload'
import { Button } from '../Button/Button'
import { EmptyState } from '../EmptyState/EmptyState'

/**
 * Помилка під час малювання сторінки не повинна лишати білий екран: показуємо,
 * що сталося, і дорогу далі. Меню навколо лишається робочим. Скидається при
 * переході на іншу адресу (`resetKey`).
 *
 * Окремий випадок — нова версія сайту: старі файли сторінки вже зникли. Тоді
 * сторінка один раз перезавантажується сама.
 */
export class ErrorBoundary extends Component {
  state = { error: null, resetKey: this.props.resetKey }

  static getDerivedStateFromError(error) {
    return { error }
  }

  static getDerivedStateFromProps(props, state) {
    if (props.resetKey !== state.resetKey) {
      return { error: null, resetKey: props.resetKey }
    }

    return null
  }

  componentDidCatch(error) {
    if (isChunkLoadError(error) && reloadOnceForNewVersion()) {
      return
    }

    console.error(error)
  }

  render() {
    const { error } = this.state

    if (!error) {
      return this.props.children
    }

    const outdated = isChunkLoadError(error)

    return (
      <EmptyState
        action={
          <Button onClick={() => window.location.reload()} variant="primary">
            Оновити сторінку
          </Button>
        }
        title={outdated ? 'Сайт оновився' : 'Сторінка не відкрилась'}
      >
        {outdated
          ? 'Ми випустили нову версію. Оновіть сторінку, щоб продовжити.'
          : 'Щось пішло не так. Оновіть сторінку; якщо не допоможе — спробуйте трохи пізніше.'}
      </EmptyState>
    )
  }
}
