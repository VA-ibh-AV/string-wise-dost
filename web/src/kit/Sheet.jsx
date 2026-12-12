import { useEffect, useRef } from 'react'
import { AnimatePresence, motion } from 'motion/react'

// Sheet: slides up from the bottom over the current screen, so a
// half-made move stays where it was (used by how-to-play guides).
// Close with the button, the backdrop, Escape, or a drag down.
export default function Sheet({ open, onClose, title, children }) {
  const panel = useRef(null)

  useEffect(() => {
    if (!open) return
    const before = document.activeElement
    const onKey = (e) => e.key === 'Escape' && onClose()
    window.addEventListener('keydown', onKey)
    panel.current?.focus()
    return () => {
      window.removeEventListener('keydown', onKey)
      before?.focus?.()
    }
  }, [open, onClose])

  return (
    <AnimatePresence>
      {open && (
        <div className="sheet-root">
          <motion.div
            className="sheet-backdrop"
            onClick={onClose}
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
          />
          <motion.div
            ref={panel}
            className="sheet"
            role="dialog"
            aria-modal="true"
            aria-label={title}
            tabIndex={-1}
            initial={{ y: '100%' }}
            animate={{ y: 0 }}
            exit={{ y: '100%' }}
            transition={{ type: 'spring', stiffness: 380, damping: 36 }}
            drag="y"
            dragConstraints={{ top: 0, bottom: 0 }}
            dragElastic={{ top: 0, bottom: 0.6 }}
            onDragEnd={(_, info) => {
              if (info.offset.y > 120 || info.velocity.y > 600) onClose()
            }}
          >
            <div className="sheet-grip" aria-hidden="true" />
            <div className="sheet-head">
              <h2 className="section-title">{title}</h2>
              <button type="button" className="icon-btn" aria-label="Close" onClick={onClose}>
                <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" aria-hidden="true">
                  <path d="M6 6l12 12M18 6 6 18" />
                </svg>
              </button>
            </div>
            <div className="sheet-content">{children}</div>
          </motion.div>
        </div>
      )}
    </AnimatePresence>
  )
}
