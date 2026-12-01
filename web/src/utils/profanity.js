const PROFANITY_PATTERNS = [
  'хуй',
  'хуё',
  'хуя',
  'бля',
  'еба',
  'еб',
  'пизд',
  'мудак',
  'гандон',
  'сука',
  'залуп',
  'долбо',
  'уеб',
  'выеб',
  'нахуй',
  'нах',
  'fuck',
  'shit',
  'bitch',
  'asshole',
  'bastard',
  'dick',
  'cunt',
  'whore',
  'slut',
];

function normalize(s) {
  return String(s || '')
    .toLowerCase()
    .replace(/[^a-zа-яё]/gi, '');
}

export function containsProfanity(text) {
  const norm = normalize(text);
  if (!norm) return false;
  return PROFANITY_PATTERNS.some((w) => norm.includes(w));
}
