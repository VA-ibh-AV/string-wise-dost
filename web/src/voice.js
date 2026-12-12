// User-facing lines in the dost voice. Lines quoted from docs/plan.md
// must stay word for word; the rest are plain, friendly English.

export const lines = {
  homeGreeting: ['Hello dost, bored?', 'Chal, ek game ho jaaye!'],
  firstWelcome: 'Hello dost, bored? Chal, boredom ka ilaaj karte hain.',
  yourTurn: 'Teri baari, dost!',
  waiting: 'Dost abhi soch mein hai...',
  tooLong: 'Zyada nahi bol rahe ho?',
  emptyInbox: 'Inbox khaali hai. Chal, dost ko chhed!',
  somethingBroke: 'Arre yaar, kuch toh gadbad hai. Phir se try kar?',
  wrongPin: 'Arre, PIN bhool gaye kya?',
  notEnough: 'Credits khatam, dost. Pehle khel, phir maang.',
}

// errorLine turns an ApiError into a line to show the player.
export function errorLine(err) {
  switch (err?.code) {
    case 'wrong_pin':
      return lines.wrongPin
    case 'locked': {
      const mins = Math.max(1, Math.ceil((err.data?.retry_after || 600) / 60))
      return `Too many wrong PINs. Try again in ${mins} min.`
    }
    case 'drawing_too_big':
      return 'That drawing is too big to send. Try fewer strokes.'
    case 'bad_drawing':
      return 'That drawing did not save. Try again?'
    case 'not_your_turn':
      return 'Not your turn yet, dost.'
    case 'ai_off':
      return 'Theme packs are not set up on the server yet.'
    case 'bad_theme':
      return 'Type a theme of 2 to 40 characters.'
    case 'too_many_packs':
      return 'Two packs a day, dost. Come back tomorrow!'
    case 'pack_too_small':
      return 'A pack needs at least 10 items.'
    case 'pack_not_in_preview':
      return 'This pack was already answered.'
    case 'bad_pack':
      return 'That deck is not available.'
    case 'nudged_recently':
      return 'Already nudged. Give your dost a few hours.'
    case 'cannot_nudge':
      return 'No need to nudge this one.'
    case 'push_failed':
      return 'Could not reach your phone. Check that Chrome alerts are on.'
    case 'alerts_off':
      return 'Alerts are not set up on the server yet.'
    case 'bad_time':
      return 'Use a time like 22:00.'
    case 'bad_name':
      return 'Name needs 2 to 20 letters or numbers.'
    case 'bad_pin':
      return 'PIN must be exactly 4 digits.'
    case 'bad_avatar':
      return 'Pick an avatar first.'
    case 'name_taken':
      return 'That name is taken. Try another one.'
    case 'invite_not_found':
    case 'invite_used':
    case 'invite_expired':
      return 'This invite link is used or expired. Ask your dost for a new one.'
    case 'not_enough_credits':
      return lines.notEnough
    case 'bad_move':
      return 'Fill everything in and mark your answer.'
    case 'bad_dare':
      return 'Write the dare first (up to 140 characters).'
    case 'bad_cost':
      return 'Set a cost of at least 1 credit.'
    case 'drawing_too_big':
      return 'That drawing is too big to send. Try fewer strokes.'
    case 'bad_drawing':
      return 'That drawing did not save. Try again?'
    case 'not_your_turn':
      return 'Not your turn yet, dost.'
    case 'ai_off':
      return 'Theme packs are not set up on the server yet.'
    case 'bad_theme':
      return 'Type a theme of 2 to 40 characters.'
    case 'too_many_packs':
      return 'Two packs a day, dost. Come back tomorrow!'
    case 'pack_too_small':
      return 'A pack needs at least 10 items.'
    case 'pack_not_in_preview':
      return 'This pack was already answered.'
    case 'bad_pack':
      return 'That deck is not available.'
    case 'nudged_recently':
      return 'Already nudged. Give your dost a few hours.'
    case 'cannot_nudge':
      return 'No need to nudge this one.'
    case 'push_failed':
      return 'Could not reach your phone. Check that Chrome alerts are on.'
    case 'alerts_off':
      return 'Alerts are not set up on the server yet.'
    case 'bad_time':
      return 'Use a time like 22:00.'
    case 'bad_name':
      return 'Give the reward a name (up to 30 characters).'
    case 'request_pending':
      return 'Your dost has not answered the last request on this one yet.'
    case 'challenge_expired':
      return 'Time up! This challenge expired.'
    case 'already_finished':
      return 'This one is already done.'
    case 'not_friends':
      return 'You can only play with your dosts.'
    case 'network_error':
      return 'No internet? Check your connection and try again.'
    default:
      return lines.somethingBroke
  }
}
