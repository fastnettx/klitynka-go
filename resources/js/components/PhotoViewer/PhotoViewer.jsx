import { useState } from 'react'
import { Button } from '../Button/Button'
import { IconButton } from '../IconButton/IconButton'
import { Modal } from '../Modal/Modal'
import './PhotoViewer.css'

const ZOOM = { min: 1, max: 4, step: 0.5 }

/**
 * Фото розвʼязку мініатюрами; клік відкриває фото на весь екран, де його
 * можна збільшити й повернути — учні часто знімають зошит боком.
 *
 * `thumbLabel(index)` — підпис мініатюри (за замовчуванням «Відкрити фото N»).
 * `onDelete(photo)` з `deleteLabel(index)` — кнопка видалення на мініатюрі;
 * `deletingId` — фото, яке зараз видаляється (його кнопка неактивна).
 */
export function PhotoViewer({ deleteLabel, deletingId = null, label, onDelete, photos, thumbLabel }) {
  const [openIndex, setOpenIndex] = useState(null)
  const [zoom, setZoom] = useState(1)
  const [rotation, setRotation] = useState(0)

  if (photos.length === 0) {
    return null
  }

  const open = (index) => {
    setOpenIndex(index)
    setZoom(1)
    setRotation(0)
  }

  const photo = openIndex === null ? null : photos[openIndex]

  return (
    <>
      <ul aria-label={label} className="photo-viewer-list">
        {photos.map((item, index) => (
          <li className={onDelete ? 'photo-viewer-item has-action' : 'photo-viewer-item'} key={item.id}>
            {item.url ? (
              <button
                aria-label={thumbLabel ? thumbLabel(index) : `Відкрити фото ${index + 1}`}
                className="photo-viewer-thumb"
                onClick={() => open(index)}
                type="button"
              >
                <img alt="" loading="lazy" src={item.url} />
              </button>
            ) : (
              <span className="photo-viewer-missing">Фото {index + 1} зараз недоступне</span>
            )}
            {onDelete && (
              <IconButton
                className="photo-viewer-delete"
                disabled={deletingId === item.id}
                icon="trash"
                label={deleteLabel ? deleteLabel(index) : `Видалити фото ${index + 1}`}
                onClick={() => onDelete(item)}
                size="sm"
              />
            )}
          </li>
        ))}
      </ul>

      {photo && (
        <Modal onClose={() => setOpenIndex(null)} size="lg" title={`Фото ${openIndex + 1} з ${photos.length}`}>
          <div className="photo-viewer-tools" role="toolbar" aria-label="Перегляд фото">
            <IconButton
              disabled={zoom <= ZOOM.min}
              icon="zoomOut"
              label="Зменшити"
              onClick={() => setZoom((value) => Math.max(ZOOM.min, value - ZOOM.step))}
            />
            <span aria-live="polite" className="photo-viewer-zoom">
              {Math.round(zoom * 100)}%
            </span>
            <IconButton
              disabled={zoom >= ZOOM.max}
              icon="zoomIn"
              label="Збільшити"
              onClick={() => setZoom((value) => Math.min(ZOOM.max, value + ZOOM.step))}
            />
            <IconButton icon="rotate" label="Повернути на 90°" onClick={() => setRotation((value) => (value + 90) % 360)} />
            {photos.length > 1 && (
              <span className="photo-viewer-nav">
                <Button disabled={openIndex === 0} onClick={() => open(openIndex - 1)} size="sm" variant="ghost">
                  Попереднє
                </Button>
                <Button disabled={openIndex === photos.length - 1} onClick={() => open(openIndex + 1)} size="sm" variant="ghost">
                  Наступне
                </Button>
              </span>
            )}
          </div>
          <div className="photo-viewer-stage" tabIndex={0}>
            {/* Гортаючи, можна дійти до фото, якого зараз немає у сховищі. */}
            {photo.url ? (
              <img
                alt={`Фото ${openIndex + 1}`}
                className="photo-viewer-image"
                src={photo.url}
                style={zoom > 1 ? { maxHeight: 'none', maxWidth: 'none', transform: `rotate(${rotation}deg)`, width: `${zoom * 100}%` } : { transform: `rotate(${rotation}deg)` }}
              />
            ) : (
              <span className="photo-viewer-missing">Фото {openIndex + 1} зараз недоступне</span>
            )}
          </div>
        </Modal>
      )}
    </>
  )
}
