import { motion } from "motion/react";

// Small looping animations for the how-to-play cards: one per game and
// step (your move, your dost's turn, what you win). Built from divs and
// inline SVG with motion, so there are no image or video files.

const loop = (duration, extra = {}) => ({
  repeat: Infinity,
  repeatDelay: 0.8,
  duration,
  ...extra,
});

// Rows: a stack of option bars. hit is the bar that lights up (-1: none);
// tag is the label it gets.
function Rows({ labels, hit = -1, tag, tone = "mint" }) {
  return (
    <div className="ga-rows">
      {labels.map((l, i) => (
        <motion.div
          key={i}
          className="ga-row"
          initial={{ opacity: 0, x: -12 }}
          animate={{ opacity: 1, x: 0 }}
          transition={{ delay: i * 0.15 }}
        >
          <span className="grow">{l}</span>
          {i === hit && (
            <motion.span
              className={`ga-tag ga-${tone}`}
              animate={{ scale: [0, 0, 1.25, 1, 1, 0] }}
              transition={loop(2.8, { times: [0, 0.25, 0.35, 0.42, 0.9, 1] })}
            >
              {tag}
            </motion.span>
          )}
        </motion.div>
      ))}
    </div>
  );
}

// Coins: coins hop up with a credit line underneath.
function Coins({ text, count = 3 }) {
  return (
    <div className="ga-center">
      <div className="ga-coins">
        {Array.from({ length: count }, (_, i) => (
          <motion.span
            key={i}
            className="ga-coin"
            animate={{ y: [0, -22, 0] }}
            transition={loop(0.9, { delay: i * 0.18, repeatDelay: 1.2 })}
          >
            ₹
          </motion.span>
        ))}
      </div>
      <strong className="ga-big">{text}</strong>
    </div>
  );
}

// Pair: two players, each with a credit badge (shared wins).
function Pair({ text }) {
  return (
    <div className="ga-center">
      <div className="row" style={{ gap: 24 }}>
        {["🙂", "😄"].map((f, i) => (
          <div key={i} className="ga-center" style={{ gap: 6 }}>
            <span className="ga-face">{f}</span>
            <motion.span
              className="ga-tag ga-mint"
              animate={{ scale: [0, 1.2, 1] }}
              transition={loop(0.6, { delay: 0.3 + i * 0.2, repeatDelay: 2 })}
            >
              {text}
            </motion.span>
          </div>
        ))}
      </div>
    </div>
  );
}

function Kite() {
  return (
    <svg viewBox="0 0 120 90" className="ga-svg" aria-hidden="true">
      <motion.path
        d="M60 8 L84 38 L60 74 L36 38 Z M60 8 L60 74 M36 38 L84 38 M60 74 Q50 82 58 86 Q66 90 56 90"
        fill="none"
        stroke="var(--text)"
        strokeWidth="3"
        strokeLinecap="round"
        strokeLinejoin="round"
        initial={{ pathLength: 0 }}
        animate={{ pathLength: [0, 1, 1] }}
        transition={loop(2.4, { times: [0, 0.7, 1] })}
      />
    </svg>
  );
}

function Lock() {
  return (
    <svg
      viewBox="0 0 24 24"
      width="16"
      height="16"
      fill="none"
      stroke="currentColor"
      strokeWidth="2.4"
      strokeLinecap="round"
      aria-hidden="true"
    >
      <rect x="5" y="11" width="14" height="10" rx="2" />
      <path d="M8 11V8a4 4 0 0 1 8 0v3" />
    </svg>
  );
}

// Board: a tic-tac-toe board playing out a short game.
function Board({ marks, line }) {
  return (
    <div className="ga-board">
      {Array.from({ length: 9 }, (_, i) => {
        const m = marks.find((x) => x.cell === i);
        return (
          <span key={i} className="ga-cell">
            {m && (
              <motion.span
                className={m.mark === "X" ? "ga-x" : "ga-o"}
                animate={{ scale: [0, 0, 1, 1, 0] }}
                transition={loop(4, { times: [0, m.at, m.at + 0.06, 0.92, 1] })}
              >
                {m.mark === "X" ? "✕" : "◯"}
              </motion.span>
            )}
          </span>
        );
      })}
      {line && (
        <svg className="ga-line" viewBox="0 0 90 90" aria-hidden="true">
          <motion.line
            x1="15"
            y1="15"
            x2="75"
            y2="75"
            stroke="var(--violet)"
            strokeWidth="5"
            strokeLinecap="round"
            animate={{ pathLength: [0, 0, 1, 1, 0] }}
            transition={loop(4, { times: [0, 0.62, 0.72, 0.92, 1] })}
          />
        </svg>
      )}
    </div>
  );
}

// Flip: a card that hides a pick and flips to show it.
function Flip({ face, delay = 0 }) {
  return (
    <motion.span
      className="ga-flip"
      animate={{ rotateY: [180, 180, 0, 0, 180] }}
      transition={loop(3, { delay, times: [0, 0.3, 0.42, 0.9, 1] })}
    >
      <span className="ga-flip-face">{face}</span>
      <span className="ga-flip-back">?</span>
    </motion.span>
  );
}

// MiniC4: a small Connect Four board; discs drop in one by one.
function MiniC4({ discs, win = [] }) {
  const cells = Array(42).fill("");
  discs.forEach(([c, m]) => (cells[c] = m));
  return (
    <div className="ga-c4">
      {cells.map((m, i) => {
        const at = discs.findIndex(([c]) => c === i);
        return (
          <span key={i} className={`ga-c4-cell${win.includes(i) ? " win" : ""}`}>
            {m && (
              <motion.span
                className={`c4-disc ${m === "X" ? "red" : "yellow"}`}
                initial={{ y: -60, opacity: 0 }}
                animate={{ y: 0, opacity: 1 }}
                transition={{ delay: 0.2 + at * 0.35, type: "spring", stiffness: 300, damping: 20 }}
              />
            )}
          </span>
        );
      })}
    </div>
  );
}

// Typing: a word or number that types itself out.
function Typing({ text, big }) {
  return (
    <div className={big ? "ga-type big" : "ga-type"}>
      {text.split("").map((ch, i) => (
        <motion.span
          key={i}
          initial={{ opacity: 0 }}
          animate={{ opacity: [0, 1, 1] }}
          transition={loop(text.length * 0.18 + 1.4, { times: [0, 0.05, 1], delay: i * 0.18, repeatDelay: 0.6 })}
        >
          {ch}
        </motion.span>
      ))}
    </div>
  );
}

// Chips: a row of chips that pop in one after another.
function Chips({ items }) {
  return (
    <div className="ga-center">
      <div className="ga-chips">
        {items.map((t, i) => (
          <motion.span
            key={i}
            className="ga-chip"
            initial={{ scale: 0 }}
            animate={{ scale: 1 }}
            transition={{ delay: 0.2 + i * 0.35, type: "spring" }}
          >
            {t}
          </motion.span>
        ))}
      </div>
    </div>
  );
}

export const GUIDE_ART = {
  two_truths: [
    () => (
      <Rows
        labels={["I met Sachin", "I can't swim", "I hate chai"]}
        hit={2}
        tag="Lie"
        tone="coral"
      />
    ),
    () => (
      <Rows
        labels={["I met Sachin", "I can't swim", "I hate chai"]}
        hit={2}
        tag="Your guess"
        tone="violet"
      />
    ),
    () => <Coins text="+3" />,
  ],
  scribble: [
    () => <Kite />,
    () => (
      <div className="ga-split">
        <Kite />
        <Rows labels={["Kite", "Diya", "Mango", "Bus"]} hit={0} tag="✓" />
      </div>
    ),
    () => <Pair text="+2" />,
  ],
  emoji_guess: [
    () => (
      <div className="ga-center">
        <div className="ga-emojis">
          {["🚂", "🌧️", "💃"].map((e, i) => (
            <motion.span
              key={i}
              animate={{ scale: [0, 0, 1.2, 1, 1, 0] }}
              transition={loop(3, {
                times: [
                  0,
                  0.1 + i * 0.15,
                  0.2 + i * 0.15,
                  0.25 + i * 0.15,
                  0.9,
                  1,
                ],
              })}
            >
              {e}
            </motion.span>
          ))}
        </div>
        <span className="ga-chip">DDLJ</span>
      </div>
    ),
    () => (
      <div className="ga-split">
        <span className="ga-emojis small">🚂🌧️💃</span>
        <Rows labels={["DDLJ", "Sholay", "Lagaan", "Don"]} hit={0} tag="✓" />
      </div>
    ),
    () => <Pair text="+2" />,
  ],
  would_you_rather: [
    () => (
      <div className="ga-two">
        <span className="ga-choice">Chai</span>
        <motion.span
          className="ga-choice picked"
          animate={{ scale: [1, 1, 1.08, 1] }}
          transition={loop(2, { times: [0, 0.4, 0.55, 0.7] })}
        >
          Coffee <Lock />
        </motion.span>
      </div>
    ),
    () => (
      <div className="ga-center">
        <motion.span
          className="ga-face"
          animate={{ rotate: [-8, 8, -8] }}
          transition={{ repeat: Infinity, duration: 1.2 }}
        >
          🤔
        </motion.span>
        <div className="ga-two">
          <span className="ga-choice">Chai</span>
          <motion.span
            className="ga-choice"
            animate={{
              backgroundColor: [
                "var(--surface)",
                "var(--surface)",
                "var(--mint)",
              ],
            }}
            transition={loop(2.2, { times: [0, 0.6, 0.7] })}
          >
            Coffee
          </motion.span>
        </div>
      </div>
    ),
    () => <Coins text="+3" />,
  ],
  know_me: [
    () => (
      <Rows
        labels={["Maggi", "Chips", "Leftovers", "Ice cream"]}
        hit={0}
        tag="My answer"
        tone="violet"
      />
    ),
    () => (
      <Rows
        labels={["Maggi", "Chips", "Leftovers", "Ice cream"]}
        hit={0}
        tag="✓"
      />
    ),
    () => <Coins text="+3" />,
  ],
  rps: [
    () => (
      <div className="ga-two">
        <motion.span
          className="ga-hand"
          animate={{ y: [0, -10, 0] }}
          transition={{ repeat: Infinity, duration: 0.5, repeatDelay: 0.4 }}
        >
          ✊
        </motion.span>
        <span className="ga-flip-back solo">
          <Lock />
        </span>
      </div>
    ),
    () => (
      <div className="ga-two" style={{ perspective: 400 }}>
        <Flip face="✊" />
        <span className="ga-vs">vs</span>
        <Flip face="✌️" />
      </div>
    ),
    () => <Coins text="+3 · tie +1" />,
  ],
  tic_tac_toe: [
    () => <Board marks={[{ cell: 4, mark: "X", at: 0.1 }]} />,
    () => (
      <Board
        marks={[
          { cell: 4, mark: "X", at: 0.05 },
          { cell: 1, mark: "O", at: 0.25 },
          { cell: 0, mark: "X", at: 0.45 },
          { cell: 2, mark: "O", at: 0.65 },
        ]}
      />
    ),
    () => (
      <Board
        marks={[
          { cell: 4, mark: "X", at: 0.05 },
          { cell: 1, mark: "O", at: 0.15 },
          { cell: 0, mark: "X", at: 0.25 },
          { cell: 2, mark: "O", at: 0.35 },
          { cell: 8, mark: "X", at: 0.5 },
        ]}
        line
      />
    ),
  ],
  connect_four: [
    () => <MiniC4 discs={[[38, "X"]]} />,
    () => <MiniC4 discs={[[38, "X"], [37, "O"], [31, "X"], [39, "O"]]} />,
    () => <MiniC4 discs={[[38, "X"], [31, "X"], [24, "X"], [17, "X"]]} win={[38, 31, 24, 17]} />,
  ],
  bulls_cows: [
    () => (
      <div className="ga-center">
        <Typing text="4271" big />
        <span className="ga-tag ga-violet">
          <Lock /> secret
        </span>
      </div>
    ),
    () => (
      <div className="ga-center">
        <Typing text="1274" big />
        <Chips items={["🐂 2 bulls", "🐄 2 cows"]} />
      </div>
    ),
    () => <Coins text="+3 · cracked in 7" />,
  ],
  word_chain: [
    () => <Typing text="mango" big />,
    () => <Chips items={["mango", "orange", "eagle", "elephant"]} />,
    () => <Coins text="+3 · longest words win" />,
  ],
  trivia: [
    () => <Rows labels={["Sri Lanka", "India", "Australia"]} hit={1} tag="✓" />,
    () => <Pair text="?/5" />,
    () => <Coins text="+3 · tie +1" />,
  ],
  dialogue: [
    () => <Typing text="Mogambo ___ hua!" />,
    () => <Rows labels={["naraz", "khush", "hairan"]} hit={1} tag="✓" />,
    () => <Coins text="+3 · tie +1" />,
  ],
};

// Games that can have theme packs: their first guide card mentions it.
export const PACK_TIP = new Set([
  "scribble",
  "emoji_guess",
  "would_you_rather",
  "know_me",
]);
