// Screens for Connect Four, Bulls and Cows, Word Chain, Trivia Duel and
// Dialogue Duel. Each game exports the same pieces as play/index.jsx:
// Make, Reveal and result, plus Turn for games with many moves and
// AnswerInput for the quiz games.
import { useEffect, useState } from 'react'
import { motion } from 'motion/react'
import { api } from '../api.js'
import { errorLine } from '../voice.js'
import { feedback } from '../kit/index.js'

// ---- Connect Four ----

const COLS = 7
const ROWS = 6

// dropRow is the row a disc would land in, or -1 when the column is full.
function dropRow(cells, col) {
  for (let r = ROWS - 1; r >= 0; r--) if (!cells[r * COLS + col]) return r
  return -1
}

function C4Board({ cells, onPick, pending, mark, line = [], last = -1 }) {
  const ghost = pending != null && pending >= 0 ? dropRow(cells, pending) * COLS + pending : -1
  return (
    <div className="c4-wrap">
      {onPick && (
        <div className="c4-cols">
          {Array.from({ length: COLS }, (_, c) => (
            <button
              key={c}
              type="button"
              className={`c4-col-btn${pending === c ? ' selected' : ''}`}
              disabled={dropRow(cells, c) < 0}
              aria-label={`Drop in column ${c + 1}`}
              onClick={() => (feedback('tap'), onPick(c))}
            >
              ▼
            </button>
          ))}
        </div>
      )}
      <div className="c4-board" role="grid" aria-label="Connect Four board">
        {cells.map((v, i) => {
          const shown = v || (i === ghost ? mark : '')
          return (
            <button
              key={i}
              type="button"
              role="gridcell"
              className={`c4-cell${line.includes(i) ? ' win' : ''}${i === ghost ? ' ghost' : ''}`}
              disabled={!onPick || dropRow(cells, i % COLS) < 0}
              aria-label={`Row ${Math.floor(i / COLS) + 1}, column ${(i % COLS) + 1}: ${v === 'X' ? 'red' : v === 'O' ? 'yellow' : 'empty'}`}
              onClick={() => onPick && dropRow(cells, i % COLS) >= 0 && (feedback('tap'), onPick(i % COLS))}
            >
              {shown && (
                <motion.span
                  className={`c4-disc ${shown === 'X' ? 'red' : 'yellow'}`}
                  initial={i === last || i === ghost ? { y: -120, opacity: 0.6 } : false}
                  animate={{ y: 0, opacity: 1 }}
                  transition={{ type: 'spring', stiffness: 380, damping: 22 }}
                />
              )}
            </button>
          )
        })}
      </div>
    </div>
  )
}

function C4Make({ onChange }) {
  const [col, setCol] = useState(null)
  useEffect(() => onChange({ payload: { cell: col }, answer: null, ready: col !== null }), [col, onChange])
  return (
    <div className="stack">
      <C4Board cells={Array(COLS * ROWS).fill('')} onPick={setCol} pending={col} mark="X" />
      <p className="muted small" style={{ margin: 0, textAlign: 'center' }}>
        You are red. Tap a column to drop your first disc.
      </p>
    </div>
  )
}

export const connectFour = {
  makeTitle: 'Your first disc',
  makeSub: 'Four in a row wins: across, down or slanted.',
  Make: C4Make,
  multiTurn: true,
  Turn({ ch, move, setMove }) {
    const mark = ch.mine ? 'X' : 'O'
    return (
      <>
        <p className="muted small" style={{ margin: 0 }}>
          You are {mark === 'X' ? 'red' : 'yellow'}. Tap a column.
        </p>
        <C4Board cells={ch.payload.cells} onPick={(c) => setMove({ cell: c })} pending={move?.cell} mark={mark} last={ch.payload.last} />
      </>
    )
  },
  Reveal: ({ ch }) => <C4Board cells={ch.payload.cells} line={ch.response?.line || []} last={ch.payload.last} />,
  result(ch, name) {
    if (ch.result === 'tie') return ['Barabar ki takkar!', 'The board is full. Nobody wins.']
    if (ch.result === 'won') return ['You won!', 'Four in a row.']
    return [`${name} won!`, `${name} got four in a row.`]
  },
}

// ---- Bulls and Cows ----

const DIGITS = 4
const PAR = 7

// validNumber: 4 digits, none repeated.
const validNumber = (s) => /^\d{4}$/.test(s) && new Set(s).size === DIGITS

function NumberInput({ value, onChange, label, autoFocus, onEnter }) {
  return (
    <input
      className="bc-input"
      inputMode="numeric"
      autoComplete="off"
      maxLength={DIGITS}
      aria-label={label}
      placeholder="• • • •"
      autoFocus={autoFocus}
      value={value}
      onChange={(e) => onChange(e.target.value.replace(/\D/g, '').slice(0, DIGITS))}
      onKeyDown={(e) => e.key === 'Enter' && onEnter && onEnter()}
    />
  )
}

function Guesses({ list }) {
  if (!list.length) return null
  return (
    <ol className="bc-guesses">
      {list.map((g, i) => (
        <li key={i}>
          <span className="bc-n">{i + 1}</span>
          <span className="bc-guess">{g.guess}</span>
          <span className="bc-score">
            <span className="bc-bull" title="Bulls: right digit, right place">
              🐂 {g.bulls}
            </span>
            <span className="bc-cow" title="Cows: right digit, wrong place">
              🐄 {g.cows}
            </span>
          </span>
        </li>
      ))}
    </ol>
  )
}

function BullsMake({ onChange }) {
  const [secret, setSecret] = useState('')
  const repeated = secret.length === DIGITS && !validNumber(secret)
  useEffect(() => onChange({ payload: {}, answer: secret, ready: validNumber(secret) }), [secret, onChange])
  return (
    <div className="stack" style={{ alignItems: 'center' }}>
      <NumberInput value={secret} onChange={setSecret} label="Your secret number" autoFocus />
      <p className={repeated ? 'fact-warn' : 'muted small'} style={{ margin: 0, textAlign: 'center' }}>
        {repeated ? 'Every digit must be different, like 4271.' : '4 different digits. It stays secret.'}
      </p>
    </div>
  )
}

export const bullsCows = {
  makeTitle: 'Pick a secret number',
  makeSub: `Your dost has to crack it in ${PAR} guesses or fewer.`,
  Make: BullsMake,
  multiTurn: true,
  turnLabel: 'Guess',
  turnHint: (ch) => {
    const n = ch.payload.guesses.length
    return n < PAR ? `Guess ${n + 1}. Crack it within ${PAR} to win.` : `Guess ${n + 1} of 10. Too late to win, but can you crack it?`
  },
  Turn({ ch, move, setMove, submit }) {
    const guess = move?.guess || ''
    return (
      <div className="stack" style={{ alignItems: 'stretch' }}>
        <p className="muted small" style={{ margin: 0 }}>
          🐂 Bull: right digit, right place. 🐄 Cow: right digit, wrong place.
        </p>
        <Guesses list={ch.payload.guesses} />
        <div style={{ display: 'flex', justifyContent: 'center' }}>
          <NumberInput value={guess} onChange={(g) => setMove(validNumber(g) ? { guess: g } : g ? { guess: g, invalid: true } : null)} label="Your guess" autoFocus onEnter={() => validNumber(guess) && submit()} />
        </div>
        {guess.length === DIGITS && !validNumber(guess) && <p className="fact-warn" style={{ textAlign: 'center' }}>Every digit must be different.</p>}
      </div>
    )
  },
  Reveal: ({ ch }) => {
    const secret = typeof ch.answer === 'string' ? ch.answer : ch.response?.secret
    return (
      <div className="stack">
        {secret && (
          <p className="bc-secret">
            Secret: <strong>{secret}</strong>
          </p>
        )}
        <Guesses list={ch.payload.guesses} />
      </div>
    )
  },
  result(ch, name) {
    const r = ch.response || {}
    const won = ch.result === 'won'
    if (ch.mine) {
      if (won) return [`You stumped ${name}!`, r.solved ? `${name} needed ${r.guesses} guesses.` : `${name} couldn't crack ${r.secret}.`]
      return [`${name} cracked it!`, `In just ${r.guesses} guesses.`]
    }
    if (won) return ['You cracked it!', `In ${r.guesses} guesses.`]
    return r.solved ? ['Cracked, but too late', `You needed ${r.guesses}. Par is ${PAR}.`] : ['Not cracked', `It was ${r.secret}.`]
  },
}

// ---- Word Chain ----

const WORDS = 20

function Chain({ board, viewerMark }) {
  return (
    <ol className="wc-chain">
      {board.words.map((w, i) => (
        <li key={i} className={`wc-word${w.by === viewerMark ? ' mine' : ''}`}>
          <span>{w.word}</span>
          <span className="wc-pts">+{w.word.length}</span>
        </li>
      ))}
    </ol>
  )
}

function Scores({ board, viewerMark, friend }) {
  const other = viewerMark === 'X' ? 'O' : 'X'
  return (
    <div className="wc-scores">
      <span>
        You <strong>{board.scores[viewerMark] || 0}</strong>
      </span>
      <span className="muted small">
        {board.words.length}/{WORDS} words
      </span>
      <span>
        {friend} <strong>{board.scores[other] || 0}</strong>
      </span>
    </div>
  )
}

function WordMake({ onChange }) {
  const [word, setWord] = useState('')
  const clean = word.trim().toLowerCase()
  useEffect(() => onChange({ payload: { word: clean }, answer: null, ready: /^[a-z]{3,15}$/.test(clean) }), [clean, onChange])
  return (
    <div className="stack">
      <input className="input wc-input" autoCapitalize="none" autoCorrect="off" spellCheck={false} maxLength={15} placeholder="mango" value={word} onChange={(e) => setWord(e.target.value.replace(/[^a-zA-Z]/g, ''))} aria-label="Your first word" autoFocus />
      <p className="muted small" style={{ margin: 0 }}>
        Any English word, 3 to 15 letters. Your dost continues from its last letter.
      </p>
    </div>
  )
}

export const wordChain = {
  makeTitle: 'Start the chain',
  makeSub: 'Each word starts with the last letter of the one before. Longer words, more points.',
  Make: WordMake,
  multiTurn: true,
  turnLabel: 'Play word',
  turnHint: (ch) => `Your word must start with “${ch.payload.next.toUpperCase()}”.`,
  Turn({ ch, move, setMove, submit, busy }) {
    const mark = ch.mine ? 'X' : 'O'
    const word = move?.word || ''
    const next = ch.payload.next
    return (
      <div className="stack">
        <Scores board={ch.payload} viewerMark={mark} friend={ch.friend.name} />
        <Chain board={ch.payload} viewerMark={mark} />
        <div className="wc-next">
          <span className="wc-letter">{next.toUpperCase()}</span>
          <input
            className="input wc-input"
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            maxLength={15}
            placeholder={`${next}…`}
            value={word}
            aria-label={`A word starting with ${next}`}
            autoFocus
            onChange={(e) => {
              const w = e.target.value.replace(/[^a-zA-Z]/g, '').toLowerCase()
              setMove(w ? { word: w, invalid: !(w.startsWith(next) && w.length >= 3) } : null)
            }}
            onKeyDown={(e) => e.key === 'Enter' && word.startsWith(next) && word.length >= 3 && submit()}
          />
        </div>
        <button
          type="button"
          className="btn btn-link"
          disabled={busy}
          onClick={() => window.confirm(`Give up? ${ch.friend.name} wins this one.`) && submit({ give_up: true })}
        >
          I give up
        </button>
      </div>
    )
  },
  Reveal: ({ ch }) => {
    const mark = ch.mine ? 'X' : 'O'
    return (
      <div className="stack">
        {ch.friend && <Scores board={ch.payload} viewerMark={mark} friend={ch.friend.name} />}
        <Chain board={ch.payload} viewerMark={mark} />
      </div>
    )
  },
  result(ch, name) {
    const r = ch.response || {}
    const mark = ch.mine ? 'X' : 'O'
    const score = `${r.scores?.[mark] ?? 0} – ${r.scores?.[mark === 'X' ? 'O' : 'X'] ?? 0}`
    if (r.gave_up) return r.gave_up === mark ? [`${name} wins`, 'You gave up. Next time!'] : ['You won!', `${name} gave up.`]
    if (ch.result === 'tie') return ['Barabar ki takkar!', `Same score: ${score}.`]
    if (ch.result === 'won') return ['You won!', `Score ${score}.`]
    return [`${name} won!`, `Score ${score}.`]
  },
}

// ---- Trivia Duel and Dialogue Duel ----

const QUIZ_SIZE = 5

function QuizQuestions({ questions, picks, onPick }) {
  return (
    <ol className="quiz-list">
      {questions.map((q, i) => (
        <li key={q.prompt_id} className="quiz-q">
          <p className="quiz-text">
            <span className="quiz-n">{i + 1}</span>
            {q.text}
          </p>
          <div className="quiz-opts" role="radiogroup" aria-label={`Question ${i + 1}`}>
            {q.options.map((o, j) => (
              <button
                key={j}
                type="button"
                role="radio"
                aria-checked={picks[i] === j}
                className={`quiz-opt${picks[i] === j ? ' selected' : ''}`}
                onClick={() => (feedback('tap'), onPick(i, j))}
              >
                {o}
              </button>
            ))}
          </div>
        </li>
      ))}
    </ol>
  )
}

function QuizMake({ game, friendId, pack, onChange }) {
  const [questions, setQuestions] = useState([])
  const [picks, setPicks] = useState([])
  const [seen, setSeen] = useState([])
  const [error, setError] = useState('')

  async function load(skip) {
    setError('')
    try {
      let r = await api.prompts(game, friendId, skip, pack)
      if (r.prompts.length < QUIZ_SIZE && skip.length) r = await api.prompts(game, friendId, [], pack)
      if (r.prompts.length < QUIZ_SIZE) {
        setError('Not enough questions in this deck yet.')
        return
      }
      setQuestions(r.prompts.map((p) => ({ prompt_id: p.id, text: p.question, options: p.options })))
      setPicks(Array(QUIZ_SIZE).fill(null))
      setSeen((s) => [...s, ...r.prompts.map((p) => p.id)])
    } catch (err) {
      setError(errorLine(err))
    }
  }
  useEffect(() => {
    load([])
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [game, friendId, pack])

  useEffect(() => {
    onChange({
      payload: { questions: questions.map(({ prompt_id, options }) => ({ prompt_id, options })) },
      answer: picks,
      ready: questions.length === QUIZ_SIZE && picks.every((p) => p !== null),
    })
  }, [questions, picks, onChange])

  return (
    <div className="stack">
      {error && <p className="form-error">{error}</p>}
      <QuizQuestions questions={questions} picks={picks} onPick={(i, j) => setPicks((ps) => ps.map((p, k) => (k === i ? j : p)))} />
      {questions.length > 0 && (
        <button type="button" className="chip-btn" style={{ alignSelf: 'center' }} onClick={() => load(seen)}>
          New set of questions
        </button>
      )}
    </div>
  )
}

function QuizAnswer({ ch, onPick }) {
  const [picks, setPicks] = useState(Array(QUIZ_SIZE).fill(null))
  useEffect(() => onPick(picks.every((p) => p !== null) ? picks : null), [picks, onPick])
  return <QuizQuestions questions={ch.payload.questions} picks={picks} onPick={(i, j) => setPicks((ps) => ps.map((p, k) => (k === i ? j : p)))} />
}

function QuizReveal({ ch }) {
  const key = ch.answer?.key
  const senderPicks = ch.answer?.picks || []
  const friendPicks = ch.response?.picks || []
  const senderName = ch.mine ? 'You' : ch.from.name
  const friendName = ch.mine ? ch.to?.name || 'Your dost' : 'You'
  return (
    <ol className="quiz-list">
      {ch.payload.questions.map((q, i) => (
        <li key={q.prompt_id} className="quiz-q">
          <p className="quiz-text">
            <span className="quiz-n">{i + 1}</span>
            {q.text}
          </p>
          <div className="quiz-opts">
            {q.options.map((o, j) => {
              const right = key && key[i] === j
              const who = [senderPicks[i] === j && senderName, friendPicks[i] === j && friendName].filter(Boolean)
              return (
                <div key={j} className={`quiz-opt reveal${right ? ' right' : ''}${who.length && key && !right ? ' wrong' : ''}`}>
                  <span>
                    {right && '✓ '}
                    {o}
                  </span>
                  {who.length > 0 && <span className="quiz-who">{who.join(', ')}</span>}
                </div>
              )
            })}
          </div>
        </li>
      ))}
    </ol>
  )
}

function quizGame({ makeTitle, makeSub, answerTitle }) {
  return {
    makeTitle,
    makeSub,
    Make: QuizMake,
    answerTitle: () => answerTitle,
    answerSub: 'Same 5 questions your dost answered. Higher score wins.',
    pickNote: 'Your answer',
    options: () => [],
    AnswerInput: QuizAnswer,
    Reveal: QuizReveal,
    result(ch, name) {
      const r = ch.response || {}
      const mine = ch.mine ? r.sender : r.responder
      const theirs = ch.mine ? r.responder : r.sender
      const sub = `You ${mine ?? 0}/5 · ${name} ${theirs ?? 0}/5`
      if (ch.result === 'tie') return ['Barabar ki takkar!', sub]
      if (ch.result === 'won') return ['You won!', sub]
      return [`${name} won!`, sub]
    },
  }
}

export const trivia = quizGame({
  makeTitle: 'Answer 5 questions',
  makeSub: 'Your dost gets the same 5. Nobody sees the right answers until the end.',
  answerTitle: 'Your 5 questions',
})

export const dialogue = quizGame({
  makeTitle: 'Finish 5 dialogues',
  makeSub: 'Pick the missing word. Your dost gets the same 5.',
  answerTitle: 'Finish the dialogues',
})
