const MONTHS_RU = [
  'Январь',
  'Февраль',
  'Март',
  'Апрель',
  'Май',
  'Июнь',
  'Июль',
  'Август',
  'Сентябрь',
  'Октябрь',
  'Ноябрь',
  'Декабрь',
];
const MONTHS_EN = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
];

let currentLang = 'ru';

export function setLanguage(lang) {
  currentLang = lang === 'en' ? 'en' : 'ru';
  try {
    localStorage.setItem('fitpulse_lang', currentLang);
  } catch {
  }
}

export function getLanguage() {
  return currentLang;
}

export function t(ru, _en) {
  return currentLang === 'en' ? _en : ru;
}

export function getMonthName(index, language) {
  if (language === 'en') return MONTHS_EN[index] || '';
  return MONTHS_RU[index] || '';
}

export { MONTHS_EN, MONTHS_RU };