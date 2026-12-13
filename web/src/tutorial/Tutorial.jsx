import Logo from "../kit/Logo.jsx";
import { useEffect, useState } from "react";
import { AnimatePresence, motion } from "motion/react";
import { api } from "../api.js";
import { GAMES } from "../games.jsx";
import { Button } from "../kit/index.js";

const loop = (duration, extra = {}) => ({
  repeat: Infinity,
  repeatDelay: 0.6,
  duration,
  ...extra,
});

function Welcome() {
  return (
    <motion.span
      className="logo tut-logo"
      initial={{ y: -120, opacity: 0 }}
      animate={{ y: 0, opacity: 1 }}
      transition={{ type: "spring", stiffness: 260, damping: 9 }}
    >
      <Logo />
    </motion.span>
  );
}

function Challenges() {
  return (
    <div className="tut-phones">
      <span className="tut-phone">🙂</span>
      <motion.span
        className="tut-note"
        animate={{
          x: [-70, 0, 70],
          y: [0, -50, 0],
          rotate: [-12, 8, -4],
          opacity: [0, 1, 1],
        }}
        transition={loop(1.6, { times: [0, 0.5, 1] })}
      >
        ✉️
      </motion.span>
      <span className="tut-phone">😄</span>
    </div>
  );
}

function Games() {
  const n = GAMES.length;
  return (
    <div className="tut-fan">
      {GAMES.map((g, i) => {
        const angle = (i - (n - 1) / 2) * Math.min(13, 120 / (n - 1)); // the fan stays within 120°
        return (
          <motion.span
            key={g.slug}
            className="tut-card"
            style={{ background: g.color, originY: 1.6 }}
            initial={{ rotate: 0, opacity: 0 }}
            animate={{ rotate: angle, opacity: 1 }}
            transition={{
              delay: 0.15 + i * 0.07,
              type: "spring",
              stiffness: 200,
              damping: 14,
            }}
          >
            <g.Icon />
          </motion.span>
        );
      })}
    </div>
  );
}

const THEME = "90s cricket";

function Packs() {
  const [typed, setTyped] = useState(0);
  useEffect(() => {
    // Type the theme, pause, then start again.
    const t = setInterval(
      () => setTyped((n) => (n > THEME.length + 12 ? 0 : n + 1)),
      120,
    );
    return () => clearInterval(t);
  }, []);
  const done = typed >= THEME.length;
  return (
    <div className="tut-packs">
      <span className="tut-input">
        {THEME.slice(0, typed)}
        <span className="tut-caret" />
      </span>
      <motion.span
        className="tut-pot"
        animate={done ? { rotate: [-8, 8, -8], y: [0, -4, 0] } : {}}
        transition={{ repeat: Infinity, duration: 0.8 }}
      >
        🍲
      </motion.span>
      <div className="row" style={{ gap: 6, minHeight: 36 }}>
        <span className="deck-chip">Classic</span>
        {done && (
          <motion.span
            className="deck-chip selected"
            initial={{ scale: 0 }}
            animate={{ scale: 1 }}
            transition={{ delay: 0.5, type: "spring" }}
          >
            {THEME}
          </motion.span>
        )}
      </div>
    </div>
  );
}

function Credits() {
  return (
    <div className="tut-jar-wrap">
      {[0, 1, 2].map((i) => (
        <motion.span
          key={i}
          className="ga-coin tut-coin"
          style={{ left: 38 + i * 22 }}
          animate={{ y: [-90, 40], opacity: [0, 1, 1, 0] }}
          transition={loop(1.1, { delay: i * 0.35, times: [0, 0.2, 0.85, 1] })}
        >
          ₹
        </motion.span>
      ))}
      <svg viewBox="0 0 120 110" className="tut-jar" aria-hidden="true">
        <path
          d="M30 20 h60 v10 q10 8 10 22 v40 q0 14 -14 14 h-52 q-14 0 -14 -14 v-40 q0 -14 10 -22z"
          fill="var(--surface)"
          stroke="var(--text)"
          strokeWidth="3"
          strokeLinejoin="round"
        />
        <path
          d="M24 70 h72 v22 q0 10 -10 10 h-52 q-10 0 -10 -10z"
          fill="var(--marigold)"
        />
      </svg>
    </div>
  );
}

function Rewards({ friend }) {
  return (
    <div style={{ perspective: 600 }}>
      <motion.div
        className="tut-coupon"
        animate={{ rotateY: [0, 0, 180, 180, 360] }}
        transition={loop(4, { times: [0, 0.2, 0.32, 0.85, 1] })}
      >
        <span className="tut-coupon-face">🍪 Cookie · 20</span>
        <span className="tut-coupon-back">
          Udhaar baaki:
          <br />
          <strong>{friend} ki cookie</strong>
        </span>
      </motion.div>
    </div>
  );
}

const SCREENS = [
  {
    Art: Welcome,
    line: "Hello dost, bored? Chaliye, boredom ka ilaaj karte hain.",
  },
  {
    Art: Challenges,
    line: "Aap apni chaal chaliye, dost free hokar jawab denge.",
    sub: "Every game is turn-based. Your dost has 24 hours to reply.",
  },
  { Art: Games, line: `${GAMES.length} games hain, jo mann kare kheliye.` },
  {
    Art: Packs,
    line: "Apna theme dijiye, Dost 30 naye words banayega. Dost approve karein, aur deck ready!",
    sub: "Theme packs for Scribble, Emoji Guess, Would You Rather and Know Me. 2 packs a day.",
  },
  {
    Art: Credits,
    line: "Kheliye, jeetiye, credits kamaiye.",
    sub: "Win games to earn credits. A cookie takes about 6 wins.",
  },
  {
    Art: Rewards,
    line: "Credits dijiye, dost se cookie aur dare lijiye. Apne rewards bhi bana sakte hain.",
  },
];

// Tutorial: the first-time walkthrough, full screen over the app. It
// shows once per player and can be replayed from Profile.
export default function Tutorial({ onDone }) {
  const [step, setStep] = useState(0);
  const [dir, setDir] = useState(1);
  const [friend, setFriend] = useState("your dost");

  useEffect(() => {
    api
      .friends()
      .then((r) => r.friends[0] && setFriend(r.friends[0].name))
      .catch(() => {});
  }, []);

  const last = step === SCREENS.length - 1;
  function go(next) {
    if (next < 0) return;
    if (next >= SCREENS.length) return onDone();
    setDir(next > step ? 1 : -1);
    setStep(next);
  }
  const { Art, line, sub } = SCREENS[step];

  return (
    <div
      className="tutorial"
      role="dialog"
      aria-modal="true"
      aria-label="Welcome to Dost"
    >
      <div className="tut-top">
        <span className="muted small">
          {step + 1} / {SCREENS.length}
        </span>
        {!last && (
          <button type="button" className="btn btn-link" onClick={onDone}>
            Skip
          </button>
        )}
      </div>
      <AnimatePresence mode="popLayout" initial={false} custom={dir}>
        <motion.div
          key={step}
          className="tut-screen"
          custom={dir}
          variants={{
            enter: (d) => ({ x: d * 300, opacity: 0 }),
            center: { x: 0, opacity: 1 },
            exit: (d) => ({ x: d * -300, opacity: 0 }),
          }}
          initial="enter"
          animate="center"
          exit="exit"
          transition={{ type: "spring", stiffness: 320, damping: 32 }}
          drag="x"
          dragConstraints={{ left: 0, right: 0 }}
          dragElastic={0.4}
          onDragEnd={(_, info) => {
            if (info.offset.x < -60) go(step + 1);
            else if (info.offset.x > 60) go(step - 1);
          }}
        >
          <div className="tut-art">
            <Art friend={friend} />
          </div>
          <h1 className="tut-line">{line}</h1>
          {sub && <p className="muted tut-sub">{sub}</p>}
        </motion.div>
      </AnimatePresence>
      <div className="tut-bottom">
        <div className="guide-dots" role="tablist" aria-label="Tutorial steps">
          {SCREENS.map((_, i) => (
            <button
              key={i}
              type="button"
              role="tab"
              aria-selected={i === step}
              aria-label={`Step ${i + 1}`}
              className={`dot${i === step ? " active" : ""}`}
              onClick={() => go(i)}
            />
          ))}
        </div>
        <Button block onClick={() => go(step + 1)}>
          {last ? "Chaliye, shuru karte hain!" : "Next"}
        </Button>
      </div>
    </div>
  );
}
