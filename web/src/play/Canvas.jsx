import { forwardRef, useCallback, useEffect, useImperativeHandle, useRef, useState } from 'react'

// Drawing canvas for Scribble. Strokes are kept as point lists so Undo
// can redraw the rest. Only the finished image is sent (no replay).
const SIZE = 600 // pixels in the exported image
const COLORS = ['#1C1640', '#E5484D', '#2E7DD7', '#1F9D55']
const WIDTHS = [6, 16]

const DrawCanvas = forwardRef(function DrawCanvas({ onChange }, ref) {
  const canvas = useRef(null)
  const strokes = useRef([])
  const current = useRef(null)
  const [color, setColor] = useState(COLORS[0])
  const [width, setWidth] = useState(WIDTHS[0])
  const [count, setCount] = useState(0)

  const redraw = useCallback(() => {
    const ctx = canvas.current.getContext('2d')
    ctx.fillStyle = '#ffffff' // white paper, also in dark mode
    ctx.fillRect(0, 0, SIZE, SIZE)
    ctx.lineCap = 'round'
    ctx.lineJoin = 'round'
    for (const s of strokes.current) {
      ctx.strokeStyle = s.color
      ctx.lineWidth = s.width
      ctx.beginPath()
      s.points.forEach(([x, y], i) => (i ? ctx.lineTo(x, y) : ctx.moveTo(x, y)))
      if (s.points.length === 1) ctx.lineTo(s.points[0][0] + 0.1, s.points[0][1])
      ctx.stroke()
    }
  }, [])

  useEffect(() => redraw(), [redraw])
  useEffect(() => onChange?.(count), [count, onChange])

  const point = (e) => {
    const r = canvas.current.getBoundingClientRect()
    return [((e.clientX - r.left) / r.width) * SIZE, ((e.clientY - r.top) / r.height) * SIZE]
  }
  function down(e) {
    e.preventDefault()
    canvas.current.setPointerCapture(e.pointerId)
    current.current = { color, width, points: [point(e)] }
    strokes.current.push(current.current)
    redraw()
  }
  function move(e) {
    if (!current.current) return
    current.current.points.push(point(e))
    redraw()
  }
  function up() {
    if (!current.current) return
    current.current = null
    setCount(strokes.current.length)
  }

  useImperativeHandle(ref, () => ({
    // toBlob: WebP where the browser can make it (Android, desktop),
    // PNG otherwise (iPhone Safari).
    toBlob: () =>
      new Promise((resolve) => {
        canvas.current.toBlob(
          (b) => (b && b.type === 'image/webp' ? resolve(b) : canvas.current.toBlob(resolve, 'image/png')),
          'image/webp',
          0.8,
        )
      }),
  }))

  return (
    <div className="stack">
      <canvas
        ref={canvas}
        width={SIZE}
        height={SIZE}
        className="draw-canvas"
        aria-label="Drawing area"
        onPointerDown={down}
        onPointerMove={move}
        onPointerUp={up}
        onPointerCancel={up}
      />
      <div className="draw-tools">
        {COLORS.map((c) => (
          <button
            key={c}
            type="button"
            className={`swatch${color === c ? ' selected' : ''}`}
            style={{ background: c }}
            aria-label={`Colour ${c}`}
            aria-pressed={color === c}
            onClick={() => setColor(c)}
          />
        ))}
        {WIDTHS.map((w) => (
          <button
            key={w}
            type="button"
            className={`swatch brush${width === w ? ' selected' : ''}`}
            aria-label={w === WIDTHS[0] ? 'Thin brush' : 'Thick brush'}
            aria-pressed={width === w}
            onClick={() => setWidth(w)}
          >
            <span style={{ width: w / 1.5, height: w / 1.5 }} />
          </button>
        ))}
        <span style={{ flex: 1 }} />
        <button
          type="button"
          className="chip-btn"
          disabled={!count}
          onClick={() => {
            strokes.current.pop()
            setCount(strokes.current.length)
            redraw()
          }}
        >
          Undo
        </button>
        <button
          type="button"
          className="chip-btn"
          disabled={!count}
          onClick={() => {
            strokes.current = []
            setCount(0)
            redraw()
          }}
        >
          Clear
        </button>
      </div>
    </div>
  )
})

export default DrawCanvas
