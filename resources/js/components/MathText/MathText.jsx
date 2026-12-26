import ReactMarkdown from 'react-markdown'
import rehypeKatex from 'rehype-katex'
import remarkMath from 'remark-math'
import 'katex/dist/katex.min.css'
import './MathText.css'

/**
 * Текст із формулами: Markdown, а формули між `$…$` (у рядку) і `$$…$$`
 * (окремим рядком) малює KaTeX.
 *
 * Сирий HTML не рендериться: react-markdown без rehype-raw показує теги як
 * текст, а посилання `javascript:` вирізає його ж фільтр адрес. Картинки
 * Markdown теж вимкнені — малюнки до задачі завантажуються окремо, а чужа
 * картинка за посиланням могла б стежити за учнем. KaTeX працює без `trust`,
 * тож `\href` і `\includegraphics` у формулах не спрацюють.
 *
 * `inline` — без абзаців: для варіантів відповіді, заголовків, рядків списку.
 * `plainLinks` — посилання стають звичайним текстом: для листування, де підпис
 * посилання міг би приховати від учня справжню адресу.
 */
const REMARK_PLUGINS = [remarkMath]

// strict: false — кирилиця всередині формули (`$S_{трикутника}$`) не сиплеться
// попередженнями в консоль. Помилки в LaTeX показуються червоним текстом
// формули, а не ламають увесь абзац.
const REHYPE_PLUGINS = [[rehypeKatex, { strict: false, throwOnError: false }]]

const BLOCKED = ['img']
const BLOCKED_INLINE = ['img', 'p']

// Небезпечну адресу (`javascript:`) фільтр react-markdown перетворює на
// порожню. Посилання з порожньою адресою відкрило б цю ж сторінку в новій
// вкладці, тож показуємо просто текст.
function Link({ children, href }) {
  if (!href) {
    return <span>{children}</span>
  }

  return (
    <a href={href} rel="noopener noreferrer nofollow" target="_blank">
      {children}
    </a>
  )
}

const COMPONENTS = { a: Link }

// Замість підпису показуємо саму адресу — видно, куди вона веде.
function PlainLink({ children, href }) {
  return <span>{href || children}</span>
}

const PLAIN_COMPONENTS = { a: PlainLink }

export function MathText({ children, className = '', inline = false, plainLinks = false }) {
  const Tag = inline ? 'span' : 'div'

  return (
    <Tag className={`math-text${inline ? ' math-text--inline' : ''}${className ? ` ${className}` : ''}`}>
      <ReactMarkdown
        components={plainLinks ? PLAIN_COMPONENTS : COMPONENTS}
        disallowedElements={inline ? BLOCKED_INLINE : BLOCKED}
        rehypePlugins={REHYPE_PLUGINS}
        remarkPlugins={REMARK_PLUGINS}
        unwrapDisallowed={inline}
      >
        {children ?? ''}
      </ReactMarkdown>
    </Tag>
  )
}
