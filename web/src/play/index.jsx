// Per-game pieces for the shared challenge screens:
//   Make:   the form on "Make a challenge"; reports { payload, answer, ready }.
//   Answer: the friend's options; reports the response (or null).
//   Reveal: what the challenge looked like, with the answer shown.
//   texts:  headings for the answer, waiting and result screens.
import { useCallback, useEffect, useRef, useState } from 'react'
import DrawCanvas from './Canvas.jsx'
import Board from './Board.jsx'
import { bullsCows, connectFour, dialogue, trivia, wordChain } from './newgames.jsx'
import { motion } from 'motion/react'
import { api } from '../api.js'
import { errorLine, lines } from '../voice.js'
import { feedback } from '../kit/index.js'

// ---- shared bits ----

function PickList({ options, pick, onPick, note }) {
  return (
    <div className="stack" role="radiogroup">
      {options.map((text, i) => (
        <button
          key={i}
          type="button"
          role="radio"
          aria-checked={pick === i}
          className={`pick-card${pick === i ? ' selected' : ''}`}
          onClick={() => {
            feedback('tap')
            onPick(i)
          }}
        >
          {text}
          {pick === i && <span className="pick-note">{note}</span>}
        </button>
      ))}
    </div>
  )
}

// RevealList: the options, the hidden answer tagged, and the friend's pick.
function RevealList({ options, answer, response, tagFor, answerTag, pickLabel }) {
  return (
    <ol className="statements">
      {options.map((text, i) => {
        const isAnswer = answer === i
        const picked = response === i
        const tag = tagFor ? tagFor(isAnswer) : isAnswer ? answerTag : null
        return (
          <li key={i} className={`statement${isAnswer ? ' lie' : ''}${picked ? ' picked' : ''}`}>
            {tag && <span className={`tag ${isAnswer ? 'tag-lie' : 'tag-true'}`}>{tag}</span>}
            <span>
              {text}
              {picked && pickLabel && <span className="pick-label">{pickLabel}</span>}
            </span>
          </li>
        )
      })}
    </ol>
  )
}

// ---- Two Truths and a Lie ----

const MAX_FACT = 120
const WARN_AT = 110
const FACT_HINTS = ['I once ate 14 golgappe in one go.', 'I have met Sachin Tendulkar at an airport.', 'I can name every Mumbai local station.']

function TwoTruthsMake({ onChange }) {
  const [facts, setFacts] = useState(['', '', ''])
  const [lie, setLie] = useState(null)
  useEffect(() => {
    onChange({
      payload: { statements: facts.map((f) => f.trim()) },
      answer: lie,
      ready: facts.every((f) => f.trim()) && lie !== null,
    })
  }, [facts, lie, onChange])
  const setFact = (i, v) => setFacts((fs) => fs.map((f, j) => (j === i ? v.slice(0, MAX_FACT) : f)))

  return (
    <fieldset className="stack" style={{ border: 0, margin: 0, padding: 0 }}>
      <legend className="sr-only">Your three facts</legend>
      {facts.map((text, i) => {
        const n = [...text].length
        const over = n >= WARN_AT
        return (
          <motion.div key={i} className={`fact-card${lie === i ? ' is-lie' : ''}`} layout>
            <div className="fact-head">
              <label htmlFor={`fact-${i}`} className="fact-label">
                Fact {i + 1}
              </label>
              {n >= 100 && <span className={`fact-count${over ? ' over' : ''}`}>{`${n} / ${MAX_FACT}`}</span>}
            </div>
            <textarea
              id={`fact-${i}`}
              className="fact-text"
              rows={2}
              maxLength={MAX_FACT}
              value={text}
              placeholder={FACT_HINTS[i]}
              onChange={(e) => setFact(i, e.target.value)}
            />
            {over && <div className="fact-warn">{lines.tooLong}</div>}
            <label className="lie-radio">
              <input type="radio" name="lie" checked={lie === i} onChange={() => setLie(i)} /> This one is the lie
            </label>
          </motion.div>
        )
      })}
    </fieldset>
  )
}

const twoTruths = {
  makeTitle: 'Write 3 facts about you',
  makeSub: "Two true, one lie. Tap the one that's the lie.",
  Make: TwoTruthsMake,
  answerTitle: () => 'Spot the lie',
  answerSub: 'Two are true, one is a lie. Tap the lie.',
  pickNote: 'Your pick: this is the lie',
  options: (p) => p.statements,
  Reveal: ({ ch, pickLabel }) => (
    <RevealList options={ch.payload.statements} answer={ch.answer} response={ch.response} tagFor={(lie) => (lie ? 'Lie' : 'True')} pickLabel={pickLabel} />
  ),
  result(ch, name) {
    const won = ch.result === 'won'
    if (ch.mine) {
      return won ? [`You fooled ${name}!`, `${name} picked a true one.`] : [`${name} caught your lie`, `${name} spotted the lie.`]
    }
    return won ? ['You caught the lie!', 'You spotted the lie.'] : [`${name} fooled you!`, 'You picked a true one.']
  },
}

// ---- question games (Would You Rather, How Well Do You Know Me) ----

const MAX_QUESTION = 80
const MAX_OPTION = 40

function QuestionMake({ game, friendId, pack, count, onChange }) {
  const [deck, setDeck] = useState([]) // prompts on offer
  const [at, setAt] = useState(0)
  const [seen, setSeen] = useState([]) // ids already shown, for Shuffle
  const [own, setOwn] = useState(false) // writing your own question
  const [save, setSave] = useState(true) // keep it in "Our questions"
  const [question, setQuestion] = useState('')
  const [options, setOptions] = useState(Array(count).fill(''))
  const [pick, setPick] = useState(null)
  const [error, setError] = useState('')

  async function load(skip) {
    try {
      const r = await api.prompts(game, friendId, skip, pack)
      if (r.prompts.length === 0 && skip.length) return load([]) // deck ran out: start over
      setDeck(r.prompts)
      setAt(0)
      setSeen((s) => [...s, ...r.prompts.map((p) => p.id)])
    } catch (e) {
      setError(errorLine(e))
    }
  }
  useEffect(() => {
    load([])
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [game, friendId, pack])

  const current = deck[at]
  useEffect(() => {
    if (own) {
      const opts = options.map((o) => o.trim())
      onChange({
        payload: { question: question.trim(), options: opts },
        answer: pick,
        save,
        ready: question.trim() && opts.every(Boolean) && new Set(opts.map((o) => o.toLowerCase())).size === count && pick !== null,
      })
    } else {
      onChange({ payload: current ? { prompt_id: current.id } : null, answer: pick, ready: !!current && pick !== null })
    }
  }, [own, question, options, pick, current, count, save, onChange])

  function shuffle() {
    feedback('tap')
    setPick(null)
    if (at + 1 < deck.length) setAt(at + 1)
    else load(seen)
  }

  if (own) {
    return (
      <div className="stack">
        <div className="fact-card">
          <label htmlFor="q-own" className="fact-label">
            Your question
          </label>
          <textarea
            id="q-own"
            className="fact-text"
            rows={2}
            maxLength={MAX_QUESTION}
            value={question}
            placeholder={count === 2 ? 'Pahadon ki trip ya beach ki trip?' : 'What do I always order at the canteen?'}
            onChange={(e) => setQuestion(e.target.value)}
          />
        </div>
        {options.map((o, i) => (
          <div key={i} className={`fact-card${pick === i ? ' is-lie' : ''}`}>
            <label htmlFor={`opt-${i}`} className="fact-label">
              Option {i + 1}
            </label>
            <input
              id={`opt-${i}`}
              className="fact-text"
              style={{ minHeight: 0, borderBottom: '1px solid var(--line)', paddingBottom: 6 }}
              placeholder={count === 2 ? `Choice ${i + 1}` : `Answer ${i + 1}`}
              maxLength={MAX_OPTION}
              value={o}
              onChange={(e) => setOptions((os) => os.map((x, j) => (j === i ? e.target.value : x)))}
            />
            <label className="lie-radio">
              <input type="radio" name="answer" checked={pick === i} onChange={() => setPick(i)} /> {count === 2 ? 'This is my real choice' : 'This is my real answer'}
            </label>
          </div>
        ))}
        {friendId > 0 && (
          <label className="save-own">
            <input type="checkbox" checked={save} onChange={(e) => setSave(e.target.checked)} />
            <span>
              Save to <strong>Our questions</strong>
              <span className="muted block">Your dost can play it back with you later.</span>
            </span>
          </label>
        )}
        <button type="button" className="btn btn-link" onClick={() => (setOwn(false), setPick(null))}>
          Pick from the list instead
        </button>
      </div>
    )
  }

  return (
    <div className="stack">
      {error && <p className="form-error">{error}</p>}
      {current && (
        <motion.div key={current.id} className="question-card" initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }}>
          <span className="h-question">{current.question}</span>
          <div className="row" style={{ gap: 8, flexWrap: 'wrap' }}>
            <button type="button" className="chip-btn" onClick={shuffle}>
              Another one
            </button>
            <button type="button" className="chip-btn" onClick={() => (setOwn(true), setPick(null))}>
              ✏️ Write your own
            </button>
          </div>
        </motion.div>
      )}
      {current && (
        <>
          <p className="fact-label" style={{ margin: 0 }}>
            Tap your real answer. It stays secret.
          </p>
          <PickList options={current.options} pick={pick} onPick={setPick} note="My answer" />
        </>
      )}
      {!current && !error && (
        <button type="button" className="btn btn-primary" onClick={() => (setOwn(true), setPick(null))}>
          ✏️ Write your own question
        </button>
      )}
    </div>
  )
}

function questionGame({ count, makeTitle, makeSub, answerTitle }) {
  return {
    makeTitle,
    makeSub,
    Make: (props) => <QuestionMake {...props} count={count} />,
    answerTitle,
    answerSub: null,
    pickNote: 'Your guess',
    question: (p) => p.question,
    options: (p) => p.options,
    Reveal: ({ ch, pickLabel }) => (
      <>
        <p className="h-question" style={{ margin: 0 }}>
          {ch.payload.question}
        </p>
        <RevealList options={ch.payload.options} answer={ch.answer} response={ch.response} answerTag={ch.mine ? 'My answer' : `${ch.friend?.name}'s answer`} pickLabel={pickLabel} />
      </>
    ),
    result(ch, name) {
      const won = ch.result === 'won'
      if (ch.mine) return won ? [`${name} knows you!`, `${name} guessed your answer.`] : [`${name} doesn't know you yet`, `${name} guessed wrong.`]
      return won ? [`You know ${name}!`, 'You guessed right.'] : ['So close!', `That's not ${name}'s answer.`]
    },
  }
}

const wouldYouRather = questionGame({
  count: 2,
  makeTitle: 'Pick a question',
  makeSub: 'Secretly tap your choice. Your dost guesses it.',
  answerTitle: (name) => `What would ${name} pick?`,
})

const knowMe = questionGame({
  count: 4,
  makeTitle: 'A question about you',
  makeSub: 'Mark your real answer. Your dost guesses it.',
  answerTitle: (name) => `What's ${name}'s answer?`,
})

// ---- Rock Paper Scissors ----

export const RPS = [
  { key: 'rock', label: 'Rock', emoji: '✊' },
  { key: 'paper', label: 'Paper', emoji: '✋' },
  { key: 'scissors', label: 'Scissors', emoji: '✌️' },
]
const rpsBy = Object.fromEntries(RPS.map((r) => [r.key, r]))

function RpsButtons({ pick, onPick }) {
  return (
    <div className="rps-row" role="radiogroup" aria-label="Rock, paper or scissors">
      {RPS.map((r) => (
        <motion.button
          key={r.key}
          type="button"
          role="radio"
          aria-checked={pick === r.key}
          className={`rps-btn${pick === r.key ? ' selected' : ''}`}
          whileTap={{ scale: 0.92 }}
          onClick={() => {
            feedback('tap')
            onPick(r.key)
          }}
        >
          <span className="rps-emoji" aria-hidden="true">
            {r.emoji}
          </span>
          {r.label}
        </motion.button>
      ))}
    </div>
  )
}

function RpsMake({ onChange }) {
  const [pick, setPick] = useState(null)
  useEffect(() => onChange({ payload: {}, answer: pick, ready: !!pick }), [pick, onChange])
  return (
    <div className="stack">
      <RpsButtons pick={pick} onPick={setPick} />
      {pick && (
        <motion.p className="bubble bubble-big" style={{ alignSelf: 'flex-start' }} initial={{ opacity: 0, scale: 0.85 }} animate={{ opacity: 1, scale: 1 }}>
          Mantra phook dunga!
        </motion.p>
      )}
    </div>
  )
}

function RpsReveal({ ch }) {
  const me = ch.mine ? ch.answer : ch.response
  const them = ch.mine ? ch.response : ch.answer
  const tile = (who, key, delay) => (
    <motion.div className="rps-tile" initial={{ rotateY: 90, opacity: 0 }} animate={{ rotateY: 0, opacity: 1 }} transition={{ delay, type: 'spring', stiffness: 300, damping: 18 }}>
      <span className="who">{who}</span>
      <span className="rps-emoji" aria-hidden="true">
        {key ? rpsBy[key].emoji : '?'}
      </span>
      <span className="row-title">{key ? rpsBy[key].label : 'Hidden'}</span>
    </motion.div>
  )
  return (
    <div className="credit-tiles">
      {tile('You', me, 0.1)}
      {tile(ch.friend?.name || 'Dost', them, 0.35)}
    </div>
  )
}

const rps = {
  makeTitle: 'Lock in your pick',
  makeSub: 'It stays hidden until your dost picks.',
  Make: RpsMake,
  answerTitle: () => 'Your pick',
  answerSub: 'Rock beats scissors, scissors beat paper, paper beats rock.',
  AnswerInput: RpsButtons,
  Reveal: RpsReveal,
  result(ch, name) {
    const mine = ch.mine ? ch.answer : ch.response
    const theirs = ch.mine ? ch.response : ch.answer
    const how = (a, b) => `${rpsBy[a].label} beats ${rpsBy[b].label.toLowerCase()}.`
    if (ch.result === 'tie') return ['Barabar ki takkar!', `You both picked ${rpsBy[mine].label.toLowerCase()}.`]
    if (ch.result === 'won') return ['You won!', how(mine, theirs)]
    return [`${name} won!`, how(theirs, mine)]
  },
}

// ---- Scribble and Emoji Guess ----

// WordPick: choose 1 of 3 words or titles from the deck.
function WordPick({ game, friendId, pack, value, onPick }) {
  const [deck, setDeck] = useState([])
  const [error, setError] = useState('')
  const [seen, setSeen] = useState([])
  const load = useCallback(
    async (skip) => {
      try {
        const r = await api.prompts(game, friendId, skip, pack)
        if (r.prompts.length === 0 && skip.length) return load([])
        setDeck(r.prompts)
        setSeen((s) => [...s, ...r.prompts.map((p) => p.id)])
      } catch (e) {
        setError(errorLine(e))
      }
    },
    [game, friendId, pack],
  )
  useEffect(() => {
    load([])
  }, [load])
  return (
    <div className="stack">
      {error && <p className="form-error">{error}</p>}
      <div className="word-row" role="radiogroup" aria-label="Pick one">
        {deck.map((p) => (
          <button
            key={p.id}
            type="button"
            role="radio"
            aria-checked={value?.id === p.id}
            className={`word-chip${value?.id === p.id ? ' selected' : ''}`}
            onClick={() => {
              feedback('tap')
              onPick(p)
            }}
          >
            {p.question}
          </button>
        ))}
      </div>
      <button type="button" className="chip-btn" style={{ alignSelf: 'flex-start' }} onClick={() => (onPick(null), load(seen))}>
        Show 3 more
      </button>
    </div>
  )
}

function ScribbleMake({ game, friendId, pack, onChange }) {
  const [word, setWord] = useState(null)
  const [strokes, setStrokes] = useState(0)
  const canvas = useRef(null)
  useEffect(() => {
    onChange({
      ready: !!word && strokes > 0,
      // Upload the finished drawing first, then send its id.
      prepare: async () => {
        const blob = await canvas.current.toBlob()
        const { id } = await api.uploadDrawing(blob)
        return { payload: { prompt_id: word.id, drawing_id: id }, answer: null }
      },
    })
  }, [word, strokes, onChange])
  if (!word) return <WordPick game={game} friendId={friendId} pack={pack} value={word} onPick={setWord} />
  return (
    <div className="stack">
      <div className="to-pill">
        <span className="grow">
          Draw: <strong>{word.question}</strong>
        </span>
        <button type="button" className="chip-btn" onClick={() => setWord(null)}>
          Change
        </button>
      </div>
      <DrawCanvas ref={canvas} onChange={setStrokes} />
      <p className="muted small" style={{ margin: 0 }}>
        No letters or numbers, dost. Only the finished drawing is sent.
      </p>
    </div>
  )
}

const EMOJI_KEYS = ['😀', '😂', '😍', '😭', '😡', '😱', '🤔', '😎', '❤️', '💔', '🔥', '⭐', '🎬', '🎵', '💃', '🕺', '👑', '🔫', '🚂', '✈️', '🏏', '🏆', '🌧️', '🌙', '👨', '👩', '👶', '👴', '🐴', '🐘', '🏠', '💰']

function EmojiMake({ game, friendId, pack, onChange }) {
  const [title, setTitle] = useState(null)
  const [emojis, setEmojis] = useState('')
  const hasLetters = /[\p{L}\p{N}]/u.test(emojis)
  useEffect(() => {
    onChange({
      ready: !!title && emojis.trim() !== '' && !hasLetters,
      payload: title ? { prompt_id: title.id, emojis } : null,
      answer: null,
    })
  }, [title, emojis, hasLetters, onChange])
  if (!title) return <WordPick game={game} friendId={friendId} pack={pack} value={title} onPick={setTitle} />
  return (
    <div className="stack">
      <div className="to-pill">
        <span className="grow">
          Describe: <strong>{title.question}</strong>
        </span>
        <button type="button" className="chip-btn" onClick={() => setTitle(null)}>
          Change
        </button>
      </div>
      <div className="fact-card">
        <label htmlFor="emoji-in" className="fact-label">
          Only emojis
        </label>
        <input
          id="emoji-in"
          className="emoji-input"
          value={emojis}
          inputMode="text"
          autoComplete="off"
          placeholder="🔫🐴🏜️"
          onChange={(e) => setEmojis(e.target.value.slice(0, 60))}
        />
        {hasLetters && <div className="fact-warn">Only emojis, dost. No letters or numbers!</div>}
      </div>
      <div className="emoji-keys">
        {EMOJI_KEYS.map((k) => (
          <button key={k} type="button" className="emoji-key" aria-label={`Add ${k}`} onClick={() => setEmojis((v) => v + k)}>
            {k}
          </button>
        ))}
        <button type="button" className="emoji-key" aria-label="Delete last emoji" onClick={() => setEmojis((v) => [...v].slice(0, -1).join(''))}>
          ⌫
        </button>
      </div>
    </div>
  )
}

function DrawingImg({ id, alt }) {
  // Drawings of games older than 30 days are cleared by a weekly job.
  const [gone, setGone] = useState(false)
  if (gone) return <div className="drawing-img drawing-gone">Drawing cleared after 30 days</div>
  return <img className="drawing-img" src={`/api/drawings/${id}`} alt={alt} onError={() => setGone(true)} />
}

function clueGame({ Make, Clue, answerTitle, pickNote, failSub }) {
  return {
    makeTitle: null,
    makeSub: null,
    Make,
    answerTitle,
    answerSub: 'Pick 1 of 4.',
    pickNote,
    Clue,
    options: (p) => p.options,
    Reveal: ({ ch, pickLabel }) => (
      <>
        <Clue ch={ch} />
        <RevealList options={ch.payload.options} answer={ch.answer} response={ch.response} answerTag="Answer" pickLabel={pickLabel} />
      </>
    ),
    result(ch, name) {
      const won = ch.result === 'won'
      const real = ch.payload.options[ch.answer]
      if (ch.mine) return won ? [`${name} got it!`, `${name} guessed ${real}.`] : [`${name} couldn't guess it`, failSub]
      return won ? ['You got it!', `It was ${real}.`] : ['Not quite!', `It was ${real}.`]
    },
  }
}

const scribble = {
  ...clueGame({
    Make: ScribbleMake,
    Clue: ({ ch }) => <DrawingImg id={ch.payload.drawing_id} alt={`${ch.from?.name || 'Your dost'}'s drawing`} />,
    answerTitle: (name) => `What did ${name} draw?`,
    pickNote: 'Your guess',
    failSub: 'Practice, dost. Practice.',
  }),
  makeTitle: 'Pick a word, then draw it',
  makeSub: 'Your dost guesses it from 4 words.',
}

const emojiGuess = {
  ...clueGame({
    Make: EmojiMake,
    Clue: ({ ch }) => <p className="emoji-clue">{ch.payload.emojis}</p>,
    answerTitle: () => 'Guess the title',
    pickNote: 'Your guess',
    failSub: 'Maybe more emojis next time.',
  }),
  makeTitle: 'Pick a title, then use emojis',
  makeSub: 'Your dost guesses it from 4 titles.',
}

// ---- Tic-tac-toe ----

function TttMake({ onChange }) {
  const [cell, setCell] = useState(null)
  useEffect(() => onChange({ payload: { cell }, answer: null, ready: cell !== null }), [cell, onChange])
  return (
    <div className="stack">
      <Board cells={Array(9).fill('')} onPick={setCell} pending={cell} mark="X" />
      <p className="muted small" style={{ margin: 0, textAlign: 'center' }}>
        You are X. Tap a square for your first move.
      </p>
    </div>
  )
}

export const ttt = {
  makeTitle: 'Your first move',
  makeSub: 'The board goes back and forth. Three in a row wins.',
  Make: TttMake,
  multiTurn: true,
  Reveal: ({ ch }) => <Board cells={ch.payload.cells} line={ch.response?.line || []} />,
  result(ch, name) {
    if (ch.result === 'tie') return ['Barabar ki takkar!', 'The board is full. Nobody wins.']
    if (ch.result === 'won') return ['You won!', 'Three in a row.']
    return [`${name} won!`, `${name} got three in a row.`]
  },
}

export const PLAY = {
  two_truths: twoTruths,
  would_you_rather: wouldYouRather,
  know_me: knowMe,
  rps,
  scribble,
  emoji_guess: emojiGuess,
  tic_tac_toe: ttt,
  connect_four: connectFour,
  bulls_cows: bullsCows,
  word_chain: wordChain,
  trivia,
  dialogue,
}
