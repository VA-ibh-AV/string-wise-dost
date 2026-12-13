// Logo: the "dost" wordmark, with the "o" drawn as a winking smiley.
// It scales with the font size of its container (.logo, .logo-big...).
export function Smiley({ size = '1em', ...props }) {
  return (
    <svg width={size} height={size} viewBox="0 0 46 46" aria-hidden="true" {...props}>
      <circle cx="23" cy="23" r="21" fill="#ffc94d" />
      <circle cx="16" cy="19" r="3.4" fill="#1c1640" />
      <path d="M27 19.5q3-3.5 6 0" stroke="#1c1640" strokeWidth="3" fill="none" strokeLinecap="round" />
      <path d="M13.5 27q9.5 9 19 0" stroke="#1c1640" strokeWidth="3.4" fill="none" strokeLinecap="round" />
    </svg>
  )
}

export default function Logo() {
  return (
    <span className="logo-word" aria-label="dost" role="img">
      <span aria-hidden="true">d</span>
      <Smiley className="logo-o" size="0.6em" />
      <span aria-hidden="true">st</span>
    </span>
  )
}
