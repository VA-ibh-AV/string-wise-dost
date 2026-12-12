import { useCallback, useEffect } from "react";
import { api } from "../api.js";
import { useAuth } from "../App.jsx";

// useSeen tracks one-time things per player (the tutorial, each game's
// guide, the theme pack tip), saved on the server with the player.
export function useSeen() {
  const { me, setMe } = useAuth();
  const seen = useCallback(
    (key) =>
      key === "tutorial"
        ? !!me?.tutorial_done
        : (me?.guides_seen || []).includes(key),
    [me],
  );
  const markSeen = useCallback(
    (key) => {
      if (!me) return;
      if (key === "tutorial") {
        if (me.tutorial_done) return;
        setMe((m) => ({ ...m, tutorial_done: true }));
        api.markSeen({ tutorial: true }).catch(() => {});
        return;
      }
      if ((me.guides_seen || []).includes(key)) return;
      setMe((m) => ({ ...m, guides_seen: [...(m.guides_seen || []), key] }));
      api.markSeen({ guide: key }).catch(() => {});
    },
    [me, setMe],
  );
  return { seen, markSeen };
}

// useFirstGuide opens a game's how-to-play guide by itself the first
// time the player meets that game (after the tutorial). After that it
// only opens from the "i" button.
export function useFirstGuide(game, open) {
  const { me } = useAuth();
  const { seen, markSeen } = useSeen();
  const ready = !!me?.tutorial_done;
  useEffect(() => {
    if (!game || !ready || seen(game.slug)) return;
    open(game);
    markSeen(game.slug);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [game?.slug, ready]);
}
