import { useState } from 'react'
import { AnimatePresence, motion } from 'motion/react'
import Sheet from './Sheet.jsx'
import Button from './Button.jsx'
import { GUIDE_ART, PACK_TIP } from '../tutorial/GuideArt.jsx'

const STEP_TITLES = ['Your move', "Your dost's turn", 'What you win']

// GuideSheet: the how-to-play guide for one game, as 3 swipeable cards
// in a bottom sheet, each with a small looping animation.
export default function GuideSheet({ game, onClose }) {
  const [step, setStep] = useState(0)
  const [dir, setDir] = useState(1)

  function go(next) {
    if (next < 0 || next > 2) return
    setDir(next > step ? 1 : -1)
    setStep(next)
  }

  function close() {
    setStep(0)
    onClose()
  }

  return (
    <Sheet open={!!game} onClose={close} title={game ? `How to play: ${game.name}` : ''}>
      {game && (
        <div className="guide">
          <div className="guide-viewport">
            <AnimatePresence mode="popLayout" initial={false} custom={dir}>
              <motion.div
                key={step}
                className="guide-card"
                style={{ background: game.color }}
                custom={dir}
                variants={{
                  enter: (d) => ({ x: d * 260, opacity: 0 }),
                  center: { x: 0, opacity: 1 },
                  exit: (d) => ({ x: d * -260, opacity: 0 }),
                }}
                initial="enter"
                animate="center"
                exit="exit"
                transition={{ type: 'spring', stiffness: 380, damping: 34 }}
                drag="x"
                dragConstraints={{ left: 0, right: 0 }}
                dragElastic={0.5}
                onDragEnd={(_, info) => {
                  if (info.offset.x < -60) go(step + 1)
                  else if (info.offset.x > 60) go(step - 1)
                }}
              >
                <span className="guide-step">{step + 1} / 3</span>
                <div className="guide-art">{GUIDE_ART[game.slug] ? GUIDE_ART[game.slug][step]() : <game.Icon />}</div>
                <h3 className="guide-title">{STEP_TITLES[step]}</h3>
                <p className="guide-text">{game.guide[step]}</p>
                {step === 0 && PACK_TIP.has(game.slug) && <p className="guide-tip">Tip: make a theme pack for new words.</p>}
              </motion.div>
            </AnimatePresence>
          </div>
          <div className="guide-dots" role="tablist" aria-label="Guide steps">
            {[0, 1, 2].map((i) => (
              <button
                key={i}
                type="button"
                role="tab"
                aria-selected={i === step}
                aria-label={STEP_TITLES[i]}
                className={`dot${i === step ? ' active' : ''}`}
                onClick={() => go(i)}
              />
            ))}
          </div>
          {step < 2 ? (
            <Button block onClick={() => go(step + 1)}>
              Next
            </Button>
          ) : (
            <Button block onClick={close}>
              Got it
            </Button>
          )}
        </div>
      )}
    </Sheet>
  )
}
