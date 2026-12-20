const PROFANITY_PATTERNS = [
  'хуй',
  'хуе',
  'хуя',
  'бля',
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
  'заеб',
  'наеб',
  'проеб',
  'разъеб',
  'отъеб',
  'отьеб',
  'подъеб',
  'подьеб',
  'перееб',
  'доеб',
  'съеб',
  'сьеб',
  'объеб',
  'изъеб',
  'въеб',
  'поеб',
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

function normalizeWord(word) {
  return String(word || '')
    .toLowerCase()
    .replace(/ё/g, 'е')
    .replace(/[^a-zа-я]/gi, '');
}

function wordHasProfanity(word) {
  if (word.startsWith('еб')) return true;
  return PROFANITY_PATTERNS.some((pattern) => word.includes(pattern));
}

export function containsProfanity(text) {
  return String(text || '')
    .split(/\s+/)
    .map(normalizeWord)
    .filter(Boolean)
    .some(wordHasProfanity);
}
