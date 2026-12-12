// Stroke icons, drawn as in the mockups. Decorative: labels sit next to them.
const svg = (size = 24, strokeWidth = 2) => ({
  width: size,
  height: size,
  viewBox: '0 0 24 24',
  fill: 'none',
  stroke: 'currentColor',
  strokeWidth,
  strokeLinecap: 'round',
  strokeLinejoin: 'round',
  'aria-hidden': true,
})

export const HomeIcon = ({ size = 24 }) => (
  <svg {...svg(size)}>
    <path d="M4 11l8-7 8 7v9H4z" />
  </svg>
)

export const InboxIcon = ({ size = 24 }) => (
  <svg {...svg(size)}>
    <path d="M4 13l3-8h10l3 8v6H4z" />
    <path d="M4 13h5l1 2h4l1-2h5" />
  </svg>
)

export const GiftIcon = ({ size = 24 }) => (
  <svg {...svg(size)}>
    <rect x="4" y="9" width="16" height="11" rx="2" />
    <path d="M12 9v11M3 9h18M12 9c-2-4-6-4-6-1s6 1 6 1zm0 0c2-4 6-4 6-1s-6 1-6 1z" />
  </svg>
)

export const PacksIcon = ({ size = 22 }) => (
  <svg {...svg(size)}>
    <path d="M5 5h14v14H5z" />
    <path d="M9 9h6v6H9z" />
  </svg>
)

export const CoinIcon = ({ size = 16 }) => (
  <svg {...svg(size)}>
    <circle cx="12" cy="12" r="9" />
    <path d="M12 7v10M9 10h4.5a1.5 1.5 0 0 1 0 3h-3a1.5 1.5 0 0 0 0 3H15" />
  </svg>
)

export const PlayIcon = ({ size = 22 }) => (
  <svg {...svg(size, 2.2)}>
    <path d="M7 5l12 7-12 7z" />
  </svg>
)

export const BackIcon = ({ size = 22 }) => (
  <svg {...svg(size, 2.2)}>
    <path d="M15 6l-6 6 6 6" />
  </svg>
)

export const CloseIcon = ({ size = 22 }) => (
  <svg {...svg(size, 2.2)}>
    <path d="M6 6l12 12M18 6L6 18" />
  </svg>
)

export const InfoIcon = ({ size = 22 }) => (
  <svg {...svg(size)}>
    <circle cx="12" cy="12" r="9" />
    <path d="M12 11v6M12 7.5h.01" />
  </svg>
)

export const ChevronIcon = ({ size = 20 }) => (
  <svg {...svg(size)}>
    <path d="M9 6l6 6-6 6" />
  </svg>
)

export const ChevronDownIcon = ({ size = 16 }) => (
  <svg {...svg(size)}>
    <path d="M6 9l6 6 6-6" />
  </svg>
)

export const ArrowIcon = ({ size = 20 }) => (
  <svg {...svg(size, 2.2)}>
    <path d="M4 12h15M13 6l6 6-6 6" />
  </svg>
)

export const PlusIcon = ({ size = 22 }) => (
  <svg {...svg(size, 2.2)}>
    <path d="M12 5v14M5 12h14" />
  </svg>
)

export const SadFace = ({ size = 36 }) => (
  <svg {...svg(size)}>
    <circle cx="12" cy="12" r="9" />
    <path d="M8.5 16a4 4 0 0 1 7 0" />
    <path d="M9 9.5h.01M15 9.5h.01" strokeWidth="3" />
  </svg>
)

export const HappyFace = ({ size = 36 }) => (
  <svg {...svg(size)}>
    <circle cx="12" cy="12" r="9" />
    <path d="M8.5 14a4 4 0 0 0 7 0" />
    <path d="M9 9.5h.01M15 9.5h.01" strokeWidth="3" />
  </svg>
)

export const ClockFace = ({ size = 36 }) => (
  <svg {...svg(size)}>
    <circle cx="12" cy="12" r="9" />
    <path d="M12 7v5l3 2" />
  </svg>
)

export const MoreIcon = ({ size = 20 }) => (
  <svg {...svg(size, 2.6)}>
    <path d="M5 12h.01M12 12h.01M19 12h.01" />
  </svg>
)

export const BellIcon = ({ size = 22 }) => (
  <svg {...svg(size)}>
    <path d="M6 16V11a6 6 0 0 1 12 0v5l2 2H4z" />
    <path d="M10 20a2 2 0 0 0 4 0" />
  </svg>
)
