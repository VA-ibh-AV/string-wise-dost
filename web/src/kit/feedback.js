// Haptics and sound. Sound is off by default (office); the phone gives a
// light vibration instead. The sound setting lives in localStorage.

const SOUND_KEY = 'dost.sound'

export function soundOn() {
  return localStorage.getItem(SOUND_KEY) === '1'
}

export function setSoundOn(on) {
  localStorage.setItem(SOUND_KEY, on ? '1' : '0')
}

const patterns = {
  tap: 8,
  success: [12, 40, 18],
  error: [30, 30, 30],
  coin: 10,
}

export function buzz(kind = 'tap') {
  if (navigator.vibrate) navigator.vibrate(patterns[kind] ?? 8)
}

let ctx

// Short synthesised tones, so there are no audio files to ship.
const tones = {
  tap: [[660, 0.04]],
  success: [
    [523, 0.08],
    [659, 0.08],
    [784, 0.14],
  ],
  error: [
    [300, 0.1],
    [220, 0.16],
  ],
  coin: [
    [988, 0.05],
    [1319, 0.1],
  ],
}

export function sound(kind = 'tap') {
  if (!soundOn()) return
  try {
    ctx ??= new AudioContext()
    let t = ctx.currentTime
    for (const [freq, dur] of tones[kind] ?? tones.tap) {
      const osc = ctx.createOscillator()
      const gain = ctx.createGain()
      osc.type = 'triangle'
      osc.frequency.value = freq
      gain.gain.setValueAtTime(0.12, t)
      gain.gain.exponentialRampToValueAtTime(0.001, t + dur)
      osc.connect(gain).connect(ctx.destination)
      osc.start(t)
      osc.stop(t + dur)
      t += dur
    }
  } catch {
    // Audio not available; ignore.
  }
}

// feedback does both: vibration always, sound only when turned on.
export function feedback(kind = 'tap') {
  buzz(kind)
  sound(kind)
}
