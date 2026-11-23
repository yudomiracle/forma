import type { Language } from './translations'

export const languages = ['ru', 'kk', 'en', 'zh'] as const
export const localeNames = { ru: 'ru-KZ', kk: 'kk-KZ', en: 'en', zh: 'zh-CN' }

export function isLanguage(value: string | null | undefined): value is Language {
  return languages.some(language => language === value)
}

export function languagePath(language: Language, privacy = false) {
  return '/' + language + (privacy ? '/privacy' : '')
}

export function preferredLanguage(): Language {
  try {
    const saved = localStorage.getItem('forma-language')
    if (isLanguage(saved)) return saved
  } catch { /* Private browsing may restrict storage. */ }
  for (const locale of navigator.languages) {
    const language = locale.split('-')[0]?.toLowerCase()
    if (isLanguage(language)) return language
  }
  return 'ru'
}
