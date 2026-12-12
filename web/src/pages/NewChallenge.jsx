import { useEffect, useState } from "react";
import {
  Navigate,
  useNavigate,
  useParams,
  useSearchParams,
} from "react-router-dom";
import { api } from "../api.js";
import { errorLine } from "../voice.js";
import { PLAY } from "../play/index.jsx";
import { gameBySlug, isPlayable } from "../games.jsx";
import { useData } from "../data.jsx";
import {
  Avatar,
  Button,
  GuideSheet,
  Shake,
  feedback,
  flyCoins,
} from "../kit/index.js";
import { FlowHeader } from "../components/Layout.jsx";
import { ArrowIcon } from "../components/Icons.jsx";
import { useFirstGuide, useSeen } from "../tutorial/seen.js";

// Make a challenge: the shared frame (header, "To" pill, send button,
// invite share). The game's own form comes from play/index.jsx.
export default function NewChallenge() {
  const { game: slug } = useParams();
  const game = gameBySlug[slug];
  const play = PLAY[slug];
  const [params, setParams] = useSearchParams();
  const navigate = useNavigate();
  const { refresh } = useData();
  const friendId = Number(params.get("friend")) || 0;
  const invite = params.get("invite") === "1";
  const pack = Number(params.get("pack")) || 0;

  const [friend, setFriend] = useState(null);
  const [move, setMove] = useState({ ready: false });
  const [guide, setGuide] = useState(null);
  const { markSeen } = useSeen();
  useFirstGuide(isPlayable(game) ? game : null, setGuide);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [shake, setShake] = useState(0);
  const [sent, setSent] = useState(null); // invite result: { invite_url }

  useEffect(() => {
    if (!friendId) return;
    api
      .friends()
      .then((r) => setFriend(r.friends.find((f) => f.id === friendId) || null));
  }, [friendId]);

  if (!isPlayable(game) || !play || (!friendId && !invite))
    return <Navigate to="/play" replace />;

  async function send(e) {
    if (!move.ready) {
      setError(errorLine({ code: "bad_move" }));
      setShake((s) => s + 1);
      feedback("error");
      return;
    }
    setBusy(true);
    setError("");
    const btn = e.currentTarget;
    try {
      // Scribble uploads its drawing first.
      const { payload, answer } = move.prepare ? await move.prepare() : move;
      const res = await api.createChallenge({
        game: game.slug,
        ...(invite ? { invite: true } : { friend_id: friendId }),
        payload,
        answer,
        ...(move.save === false ? { save: false } : {}),
      });
      flyCoins(btn, 4);
      if (PACK_GAMES.has(game.slug)) markSeen("pack_tip"); // the tip goes away after one game
      refresh();
      if (invite) setSent(res);
      else navigate(`/c/${res.id}`, { replace: true });
    } catch (err) {
      setError(errorLine(err));
      feedback("error");
    } finally {
      setBusy(false);
    }
  }

  if (sent) return <InviteShare url={sent.invite_url} game={game} />;

  const toName = invite ? "a new dost" : friend?.name || "…";
  const Make = play.Make;

  return (
    <main className="page">
      <FlowHeader
        title={game.name}
        onBack={() => navigate(-1)}
        onInfo={() => setGuide(game)}
        infoLabel={`How to play ${game.name}`}
      />

      <div className="to-pill">
        {friend ? (
          <Avatar person={friend} size="sm" />
        ) : (
          <span className="avatar avatar-sm dost-badge">+</span>
        )}
        <span className="grow">
          To <strong>{toName}</strong>
        </span>
        <button
          type="button"
          className="chip-btn"
          onClick={() => navigate(`/play?game=${game.slug}`)}
        >
          Change
        </button>
      </div>

      <div>
        <h1 className="h-flow">{play.makeTitle}</h1>
        <p className="muted small" style={{ marginTop: 4, fontSize: 14 }}>
          {play.makeSub}
        </p>
      </div>

      {PACK_GAMES.has(game.slug) && friendId > 0 && (
        <DeckPicker
          game={game.slug}
          friendId={friendId}
          pack={pack}
          onPick={(id) => {
            const next = new URLSearchParams(params);
            if (id) next.set("pack", id);
            else next.delete("pack");
            setMove({ ready: false });
            setParams(next, { replace: true });
          }}
        />
      )}

      <Shake trigger={shake}>
        <Make
          key={pack}
          game={game.slug}
          friendId={friendId}
          pack={pack}
          onChange={setMove}
        />
      </Shake>

      {error && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}

      <div className="sticky-cta">
        <Button
          block
          onClick={send}
          disabled={busy}
          aria-disabled={!move.ready}
        >
          {busy
            ? "Sending…"
            : invite
              ? "Make invite link"
              : `Send to ${friend?.name || "dost"}`}
          {!busy && <ArrowIcon />}
        </Button>
      </div>

      <GuideSheet game={guide} onClose={() => setGuide(null)} />
    </main>
  );
}

const PACK_GAMES = new Set([
  "scribble",
  "emoji_guess",
  "would_you_rather",
  "know_me",
]);

// DeckPicker: Classic or one of the pair's approved theme packs, plus a
// link to make a new one.
function DeckPicker({ game, friendId, pack, onPick }) {
  const navigate = useNavigate();
  const { seen, markSeen } = useSeen();
  const tip = !seen("pack_tip");
  const [packs, setPacks] = useState([]);
  useEffect(() => {
    api
      .packs(friendId, game)
      .then((r) => setPacks(r.packs.filter((p) => p.status === "approved" && p.count > 0)))
      .catch(() => setPacks([]));
  }, [friendId, game]);
  return (
    <>
      <div className="deck-row" role="radiogroup" aria-label="Deck">
        <button
          type="button"
          role="radio"
          aria-checked={!pack}
          className={`deck-chip${!pack ? " selected" : ""}`}
          onClick={() => onPick(0)}
        >
          Classic
        </button>
        {packs.map((p) => (
          <button
            key={p.id}
            type="button"
            role="radio"
            aria-checked={pack === p.id}
            className={`deck-chip${pack === p.id ? " selected" : ""}`}
            onClick={() => onPick(p.id)}
          >
            {p.custom ? `✏️ ${p.theme}` : p.theme}
          </button>
        ))}
        <button
          type="button"
          className={`deck-chip deck-new${tip ? " has-tip" : ""}`}
          onClick={() => {
            markSeen("pack_tip");
            navigate(`/packs/new?game=${game}&friend=${friendId}`);
          }}
        >
          + New theme pack
        </button>
      </div>
      {tip && (
        <p className="deck-tip">New! Make your own deck with a theme pack.</p>
      )}
    </>
  );
}

// InviteShare: after an invite challenge is made, share its link.
function InviteShare({ url, game }) {
  const navigate = useNavigate();
  const [copied, setCopied] = useState(false);
  const text = `Chaliye, ek game ho jaaye! I sent you ${game.name} on Dost:`;

  async function share() {
    if (navigator.share) {
      try {
        await navigator.share({ title: "Dost", text, url });
        return;
      } catch {
        // Share sheet closed; fall through to WhatsApp.
      }
    }
    window.open(
      `https://wa.me/?text=${encodeURIComponent(`${text} ${url}`)}`,
      "_blank",
      "noopener",
    );
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
    } catch {
      setCopied(false);
    }
  }

  return (
    <main className="page">
      <FlowHeader
        title={game.name}
        close
        onBack={() => navigate("/inbox?tab=waiting", { replace: true })}
      />
      <div>
        <h1 className="h-flow">Your move is ready!</h1>
        <p className="muted small" style={{ marginTop: 4, fontSize: 14 }}>
          Send this link to your dost. When they join, the challenge waits for
          them, and their 24 hours start then.
        </p>
      </div>
      <div className="share-box">
        <span className="share-link">{url}</span>
        <div className="row">
          <button type="button" className="pill-btn pill-ink" onClick={copy}>
            {copied ? "Copied!" : "Copy link"}
          </button>
          <span className="small" style={{ color: "var(--text-3)" }}>
            One use · works for 7 days
          </span>
        </div>
      </div>
      <div className="sticky-cta">
        <Button block onClick={share}>
          Share on WhatsApp
        </Button>
        <button
          type="button"
          className="btn btn-link btn-block"
          onClick={() => navigate("/inbox?tab=waiting", { replace: true })}
        >
          Done
        </button>
      </div>
    </main>
  );
}
