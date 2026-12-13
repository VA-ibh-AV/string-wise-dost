// User-facing lines in the dost voice: polite Hinglish (the "aap" form,
// never tu or tum). docs/dost-lines.md lists every line for review.

export const lines = {
  homeGreeting: ['Hello dost, bored?', 'Chaliye, ek game ho jaaye!'],
  firstWelcome: 'Hello dost, bored? Chaliye, boredom ka ilaaj karte hain.',
  yourTurn: 'Aapki baari, dost!',
  waiting: 'Dost abhi soch rahe hain...',
  tooLong: 'Thoda zyada ho gaya, dost?',
  emptyInbox: 'Inbox khaali hai. Dost ko ek game bhejiye!',
  somethingBroke: 'Arre, kuch gadbad ho gayi. Ek baar phir try kijiye?',
  wrongPin: 'Arre, PIN bhool gaye kya?',
  notEnough: 'Credits kam pad gaye, dost. Thoda khel lijiye, phir maangiye.',
  packCooking: 'Masala daal rahe hain, tab tak ek chai pee lijiye.',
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
      return 'Type a theme of 2 to 150 characters.'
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
    case 'column_full':
      return 'Yeh column bhar gaya hai. Doosra chuniye.'
    case 'bad_number':
      return 'Chaar alag-alag digits chahiye, jaise 4271.'
    case 'already_guessed':
      return 'Yeh number aap pehle try kar chuke hain.'
    case 'bad_word':
      return 'Sirf English letters, 3 se 15 letters ka word.'
    case 'wrong_letter':
      return 'Word us letter se shuru hona chahiye.'
    case 'used_word':
      return 'Yeh word pehle aa chuka hai. Koi naya sochiye!'
    case 'not_a_word':
      return 'Yeh word dictionary mein nahi mila. Koi aur try kijiye?'
    case 'too_many_replies':
      return 'Bas, itna kaafi hai. Agle game mein baat karte hain!'
    case 'bad_reply':
      return 'Reply ek line ki rakhiye (up to 80 characters).'
    case 'not_finished':
      return 'Game khatam hone ke baad react kar sakte hain.'
    case 'bad_cost':
      return 'Set a cost of at least 20 credits.'
    case 'drawing_too_big':
      return 'That drawing is too big to send. Try fewer strokes.'
    case 'bad_drawing':
      return 'That drawing did not save. Try again?'
    case 'not_your_turn':
      return 'Not your turn yet, dost.'
    case 'ai_off':
      return 'Theme packs are not set up on the server yet.'
    case 'bad_theme':
      return 'Type a theme of 2 to 150 characters.'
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
