import { useCallback, useEffect, useLayoutEffect, useState } from "react";
import { createPortal } from "react-dom";
import { AnimatePresence, motion } from "motion/react";
import { useAuth } from "../App.jsx";
import { useSeen } from "./seen.js";

// The interactive walkthrough: a spotlight moves over the real screen,
// one part at a time, with a short tip next to it. Parts are marked in
// the pages with data-tour="name". A step whose part is not on screen
// (hidden on this layout, or not there yet, like a streak) is skipped.
//
// There are three walkthroughs, each shown once per player after the
// tutorial: "tour_turn" on the first game that is your turn, "tour_result"
// on the first result, and "tour_home" on Home.

// target finds the first visible element marked data-tour=name.
function target(name) {
  for (const el of document.querySelectorAll(`[data-tour="${name}"]`)) {
    const r = el.getBoundingClientRect();
    if (r.width > 0 && r.height > 0) return el;
  }
  return null;
}

const PAD = 6;
const GAP = 12;
const CARD_W = 320;

// Tour plays steps ({target, title, text}) over the page.
export function Tour({ steps, onDone }) {
  const [list, setList] = useState(null);
  const [i, setI] = useState(0);
  const [rect, setRect] = useState(null);

  // Keep only the steps whose part is on screen now.
  useEffect(() => {
    setList(steps.filter((s) => target(s.target)));
  }, [steps]);

  const step = list?.[i];

  const measure = useCallback(() => {
    const el = step && target(step.target);
    if (!el) return setRect(null);
    const r = el.getBoundingClientRect();
    setRect({ top: r.top, left: r.left, width: r.width, height: r.height });
  }, [step]);

  // Bring the part into view, then measure it once scrolling settles.
  useLayoutEffect(() => {
    const el = step && target(step.target);
    if (!el) return;
    el.scrollIntoView({ block: "center", behavior: "smooth" });
    measure();
    const t = setTimeout(measure, 450);
    return () => clearTimeout(t);
  }, [step, measure]);

  useEffect(() => {
    window.addEventListener("resize", measure);
    window.addEventListener("scroll", measure, true);
    return () => {
      window.removeEventListener("resize", measure);
      window.removeEventListener("scroll", measure, true);
    };
  }, [measure]);

  useEffect(() => {
    if (list && list.length === 0) onDone();
  }, [list, onDone]);

  const last = !!list && i === list.length - 1;
  const next = useCallback(() => {
    if (last) onDone();
    else setI((n) => n + 1);
  }, [last, onDone]);

  useEffect(() => {
    if (!step) return;
    const onKey = (e) => {
      if (e.key === "Escape") onDone();
      if (e.key === "ArrowRight") next();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [step, next, onDone]);

  if (!list || !step) return null;

  // The tip goes below the part when there is room, else above it.
  const vw = window.innerWidth;
  const vh = window.innerHeight;
  const w = Math.min(CARD_W, vw - 32);
  let card = { left: 16, top: vh / 2 - 80 };
  if (rect) {
    const below = rect.top + rect.height + PAD + GAP;
    const left = Math.min(Math.max(16, rect.left + rect.width / 2 - w / 2), vw - w - 16);
    card =
      vh - below > 190
        ? { left, top: below }
        : { left, bottom: vh - rect.top + PAD + GAP };
  }

  return createPortal(
    <div className="tour" role="dialog" aria-modal="true" aria-label="Walkthrough">
      {/* Clicks outside the tip do nothing, so the page can't be used mid-tour. */}
      <div className="tour-block" />
      {rect && (
        <motion.div
          className="tour-spot"
          initial={false}
          animate={{
            top: rect.top - PAD,
            left: rect.left - PAD,
            width: rect.width + PAD * 2,
            height: rect.height + PAD * 2,
          }}
          transition={{ type: "spring", stiffness: 260, damping: 30 }}
        />
      )}
      <AnimatePresence mode="wait">
        <motion.div
          key={i}
          className="tour-card"
          style={{ width: w, ...card }}
          initial={{ opacity: 0, y: 8 }}
          animate={{ opacity: 1, y: 0 }}
          exit={{ opacity: 0 }}
          transition={{ duration: 0.2 }}
        >
          <div className="tour-head">
            <strong>{step.title}</strong>
            <span className="muted small">
              {i + 1} / {list.length}
            </span>
          </div>
          <p>{step.text}</p>
          <div className="tour-actions">
            {!last && (
              <button type="button" className="btn btn-link" onClick={onDone}>
                Skip
              </button>
            )}
            {i > 0 && (
              <button type="button" className="chip-btn" onClick={() => setI(i - 1)}>
                Back
              </button>
            )}
            <button type="button" className="pill-btn pill-violet" onClick={next} autoFocus>
              {last ? "Samajh gaya!" : "Next"}
            </button>
          </div>
        </motion.div>
      </AnimatePresence>
    </div>,
    document.body,
  );
}

// useTour runs one walkthrough once per player when ready is true (the
// tutorial is done and nothing else is open). force replays it.
export function useTour(key, ready, force = false) {
  const { me } = useAuth();
  const { seen, markSeen } = useSeen();
  const [open, setOpen] = useState(false);
  const want = !!me?.tutorial_done && ready && (force || !seen(key));
  useEffect(() => {
    if (!want) return;
    // Let the page settle (data, animations) before the spotlight starts.
    const t = setTimeout(() => setOpen(true), 900);
    return () => clearTimeout(t);
  }, [want]);
  const done = useCallback(() => {
    setOpen(false);
    markSeen(key);
  }, [key, markSeen]);
  return [open, done];
}

// The steps of each walkthrough.

export function turnSteps(friend) {
  return [
    {
      target: "from",
      title: "Dost ki chaal",
      text: `${friend} ne yeh game bheja hai. Jawab dene ke liye 24 ghante hain, jab free hon tab kheliye.`,
    },
    {
      target: "move",
      title: "Aapki baari",
      text: "Yahan apni chaal chaliye. Jab tak aap lock nahi karte, kuch nahi jaata.",
    },
    {
      target: "info",
      title: "Rules bhool gaye?",
      text: "Yeh 'i' dabaiye, game samjhane wala chhota guide khul jaayega.",
    },
    {
      target: "lock",
      title: "Pakka?",
      text: "Chaal chal li? Yahan dabaiye. Jeet par credits milte hain!",
    },
  ];
}

export const RESULT_STEPS = [
  {
    target: "earned",
    title: "Credits mile",
    text: "Har jeet par credits milte hain. Inse dost se rewards lijiye.",
  },
  {
    target: "line",
    title: "Dost ki line",
    text: "Har result par Dost kuch kehta hai. Pasand aaye toh Haha, nahi toh Meh.",
  },
  {
    target: "talk",
    title: "Kuch kehna hai?",
    text: "Emoji ya chhota sa jawab bhejiye. Dost ko alert jaayega.",
  },
  {
    target: "score",
    title: "Poora hisaab",
    text: "Aap dono ka score, streak aur best games yahan dekhiye.",
  },
  {
    target: "rematch",
    title: "Ab aapki chaal",
    text: "Wahi game ya koi naya chuniye aur dost ko bhejiye. Ab unki baari!",
  },
];

export function homeSteps(gameCount) {
  return [
    {
      target: "turn",
      title: "Aapki baari",
      text: "Jo games aapke jawab ka intezaar kar rahe hain, woh yahan dikhte hain.",
    },
    {
      target: "play",
      title: "Naya game",
      text: "Dost chuniye, game chuniye, aur apni chaal chaliye.",
    },
    {
      target: "games",
      title: `${gameCount} games`,
      text: "Kisi bhi game par tap karke shuru kijiye. Har game pehli baar ek chhota guide dikhata hai.",
    },
    {
      target: "streak",
      title: "Streak",
      text: "Roz ek game kheliye aur streak badhaiye. Har 7 din par dono ko +5 credits.",
    },
    {
      target: "feed",
      title: "Dost feed",
      text: "Aap dono ke games ke mazedaar pal yahan aate hain. Har Sunday hafte ka hisaab bhi.",
    },
    {
      target: "credits",
      title: "Aapke credits",
      text: "Jeetiye aur credits jodiye. 20 credits mein ek cookie!",
    },
    {
      target: "nav-rewards",
      title: "Rewards",
      text: "Credits dekar dost se cookie ya dare lijiye, ya milkar apne rewards banaiye.",
    },
    {
      target: "nav-inbox",
      title: "Inbox",
      text: "Saare games ek jagah: aapki baari, intezaar aur khatam hue.",
    },
    {
      target: "profile",
      title: "Profile",
      text: "Alerts on kijiye taaki baari aate hi pata chale. Avatar bhi yahan badaliye.",
    },
  ];
}
