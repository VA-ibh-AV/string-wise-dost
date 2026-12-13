// Shared form pieces for login and signup.
import { tintFor } from '../format.js'

// Emoji avatars, in groups for the picker. Any emoji works on the server;
// these are the ones offered.
export const AVATAR_GROUPS = [
  ['Faces', ['😎', '🤓', '😇', '🥳', '🤠', '😜', '🤩', '😴', '🤔', '🥸', '👻', '🤖', '👽', '💀', '🧙']],
  ['Animals', ['🐯', '🦁', '🐼', '🦊', '🐸', '🐵', '🐶', '🐱', '🐨', '🐰', '🦄', '🐙', '🦋', '🐧', '🦉']],
  ['Food', ['🍕', '☕', '🍩', '🌮', '🍔', '🍟', '🍦', '🍪', '🥭', '🍉', '🧋', '🌶️', '🍫', '🥥', '🍜']],
  ['Fun', ['🏏', '⚽', '🎧', '🎮', '🎸', '🎨', '📚', '🚀', '⚡', '🌻', '🌈', '🔥', '💎', '🎯', '🏆']],
]
export const AVATARS = AVATAR_GROUPS.flatMap(([, list]) => list)

export function NameField({ value, onChange, autoFocus }) {
  return (
    <label className="field">
      <span className="field-label">Name</span>
      <input
        className="input"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        autoComplete="username"
        autoCapitalize="words"
        maxLength={20}
        required
        autoFocus={autoFocus}
      />
    </label>
  )
}

export function PinField({ value, onChange, label = '4-digit PIN', isNew }) {
  return (
    <label className="field">
      <span className="field-label">{label}</span>
      <input
        className="input pin-input"
        value={value}
        onChange={(e) => onChange(e.target.value.replace(/\D/g, '').slice(0, 4))}
        type="password"
        inputMode="numeric"
        pattern="[0-9]{4}"
        autoComplete={isNew ? 'new-password' : 'current-password'}
        maxLength={4}
        required
      />
    </label>
  )
}

export function AvatarPicker({ value, onChange, label = 'Pick an avatar (optional: your initials show without one)' }) {
  return (
    <fieldset className="field avatar-picker">
      <legend className="field-label">{label}</legend>
      {AVATAR_GROUPS.map(([group, list]) => (
        <div key={group} className="avatar-group">
          <span className="avatar-group-name">{group}</span>
          <div className="avatar-grid">
            {list.map((a) => (
              <button
                key={a}
                type="button"
                className={`avatar-choice${value === a ? ' selected' : ''}`}
                aria-pressed={value === a}
                aria-label={`Avatar ${a}`}
                style={{ background: tintFor(a)[0] }}
                onClick={() => onChange(value === a ? '' : a)}
              >
                {a}
              </button>
            ))}
          </div>
        </div>
      ))}
    </fieldset>
  )
}
