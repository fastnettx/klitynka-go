import './Card.css'

/**
 * Поверхня-аркуш. `as` міняє тег (section, article, li); `interactive` додає
 * реакцію на наведення — для карток, усередині яких одна велика кнопка чи
 * посилання.
 */
export function Card({
  as: Tag = 'div',
  children,
  className = '',
  interactive = false,
  padding = 'md',
  ...rest
}) {
  return (
    <Tag
      className={`card card--pad-${padding}${interactive ? ' card--interactive' : ''} ${className}`.trim()}
      {...rest}
    >
      {children}
    </Tag>
  )
}
