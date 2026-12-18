export const PASSWORD_MIN_LENGTH = 8;

const LETTER_RE = /\p{L}/u;
const UPPER_RE = /\p{Lu}/u;
const LOWER_RE = /\p{Ll}/u;
const DIGIT_RE = /\d/u;
const SPECIAL_RE = /[^\p{L}\p{Nd}\s]/u;

const KEYBOARD_ROWS = [
  'qwertyuiop',
  'asdfghjkl',
  'zxcvbnm',
  '1234567890',
  'йцукенгшщзхъ',
  'фывапролджэ',
  'ячсмитьбюё',
];

const KEYBOARD_SEQUENCES = new Set();
for (const row of KEYBOARD_ROWS) {
  const chars = [...row];
  for (const sequence of [chars, [...chars].reverse()]) {
    for (let i = 0; i + 3 <= sequence.length; i += 1) {
      KEYBOARD_SEQUENCES.add(sequence.slice(i, i + 3).join(''));
    }
  }
}

const COMMON_WORDS = [
  'password',
  'passw0rd',
  'passwd',
  'qwerty',
  'qwertz',
  'azerty',
  'admin',
  'administrator',
  'root',
  'user',
  'test',
  'guest',
  'login',
  'letmein',
  'welcome',
  'monkey',
  'dragon',
  'football',
  'baseball',
  'iloveyou',
  'sunshine',
  'princess',
  'trustno1',
  'master',
  'secret',
  'changeme',
  'default',
  'fitness',
  'fitpulse',
  'pulse',
  'workout',
  'training',
  'health',
  'sport',
  'coach',
  'trainer',
  'muscle',
  'cardio',
  'protein',
  'nutrition',
  'runner',
  'diet',
  'yoga',
  'pass',
  'love',
  'birthday',
  'birthdate',
  'qazwsx',
  '1q2w3e4r',
  '1qaz2wsx',
  'пароль',
  'привет',
  'йцукен',
  'фыва',
  'админ',
  'фитпульс',
  'тренировка',
  'здоровье',
  'спорт',
  'фитнес',
  'секрет',
  'рождения',
  'датарождения',
  'годрождения',
];

const SEPARATED_DATE_RE =
  /(0?[1-9]|[12]\d|3[01])[.\-_/](0?[1-9]|1[0-2])[.\-_/](\d{2}|\d{4})/;
const YEAR_RE = /(19|20)\d{2}/;
const EIGHT_DIGITS_RE = /\d{8}/;

function hasSequentialPattern(lower) {
  const chars = [...lower];
  for (let i = 0; i + 3 <= chars.length; i += 1) {
    if (KEYBOARD_SEQUENCES.has(chars.slice(i, i + 3).join(''))) {
      return true;
    }
  }
  for (let i = 0; i + 3 <= chars.length; i += 1) {
    const window = chars.slice(i, i + 3);
    const allDigits = window.every((ch) => DIGIT_RE.test(ch));
    const allLetters = window.every((ch) => LETTER_RE.test(ch));
    if (!allDigits && !allLetters) {
      continue;
    }
    const [a, b, c] = window.map((ch) => ch.codePointAt(0));
    if ((b === a + 1 && c === b + 1) || (b === a - 1 && c === b - 1)) {
      return true;
    }
  }
  return false;
}

function hasCommonWord(lower) {
  return COMMON_WORDS.some((word) => lower.includes(word));
}

function hasDateOrYear(password) {
  return (
    YEAR_RE.test(password) ||
    EIGHT_DIGITS_RE.test(password) ||
    SEPARATED_DATE_RE.test(password)
  );
}

function countBlockRepeats(chars, start, size) {
  const block = chars.slice(start, start + size).join('');
  let repeats = 1;
  while (start + (repeats + 1) * size <= chars.length) {
    const next = chars
      .slice(start + repeats * size, start + (repeats + 1) * size)
      .join('');
    if (next !== block) break;
    repeats += 1;
  }
  return repeats;
}

function hasRepeatedPattern(lower) {
  const chars = [...lower];
  for (let start = 0; start < chars.length; start += 1) {
    for (let size = 1; size <= 4 && start + size * 2 <= chars.length; size += 1) {
      const repeats = countBlockRepeats(chars, start, size);
      if (size === 1 ? repeats >= 3 : repeats >= 2) return true;
    }
  }
  return false;
}

export function validatePassword(password) {
  const value = String(password ?? '');
  if ([...value].length < PASSWORD_MIN_LENGTH) {
    return 'Пароль должен содержать минимум 8 символов';
  }
  if (!LETTER_RE.test(value)) {
    return 'Пароль должен содержать буквы';
  }
  if (!UPPER_RE.test(value)) {
    return 'Пароль должен содержать заглавные буквы';
  }
  if (!LOWER_RE.test(value)) {
    return 'Пароль должен содержать строчные буквы';
  }
  if (!DIGIT_RE.test(value)) {
    return 'Пароль должен содержать цифры';
  }
  if (!SPECIAL_RE.test(value)) {
    return 'Пароль должен содержать спецсимволы';
  }
  const lower = value.toLowerCase();
  if (hasSequentialPattern(lower)) {
    return 'Пароль не должен содержать последовательности символов (например, 1234 или abcd)';
  }
  if (hasCommonWord(lower)) {
    return 'Пароль не должен содержать распространённые слова';
  }
  if (hasDateOrYear(value)) {
    return 'Пароль не должен содержать даты и годы рождения';
  }
  if (hasRepeatedPattern(lower)) {
    return 'Пароль не должен содержать повторяющиеся символы';
  }
  return '';
}
