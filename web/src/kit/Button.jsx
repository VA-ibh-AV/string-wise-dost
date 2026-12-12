import { motion } from 'motion/react'
import { Link } from 'react-router-dom'
import { buzz } from './feedback.js'

const MotionLink = motion.create(Link)

// Button: big, round, bouncy. variant: primary | ghost | soft | danger.
// Pass `to` to render a router link styled as a button.
export default function Button({ variant = 'primary', block, to, className = '', onClick, children, ...rest }) {
  const cls = `btn btn-${variant}${block ? ' btn-block' : ''} ${className}`.trim()
  const press = { whileTap: rest.disabled ? undefined : { scale: 0.96, y: 2 } }
  const handleClick = (e) => {
    buzz('tap')
    onClick?.(e)
  }
  if (to) {
    return (
      <MotionLink to={to} className={cls} onClick={handleClick} {...press} {...rest}>
        {children}
      </MotionLink>
    )
  }
  return (
    <motion.button type="button" className={cls} onClick={handleClick} {...press} {...rest}>
      {children}
    </motion.button>
  )
}
