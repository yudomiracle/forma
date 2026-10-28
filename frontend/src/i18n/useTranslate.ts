import { computed, inject, reactive, ref, type Ref } from 'vue'
import { kkOverrides } from './kkOverrides'
import type { Language } from './translations'

// Общий реактивный кеш для всех компонентов
const translationCache = reactive(new Map<string, string>())

// Запросы, которые уже выполняются
const pendingRequests = new Map<string, Promise<string>>()

// Неудачные запросы, чтобы не повторять их бесконечно
const failedRequests = new Set<string>()

const STORAGE_PREFIX = 'forma-translation:'

// Проверяем, что перевод не содержит технических тегов
function isValidTranslation(value: unknown): value is string {
  if (typeof value !== 'string' || !value.trim()) {
    return false
  }

  // MyMemory иногда возвращает HTML и служебные плейсхолдеры
  if (/<[^>]+>|&lt;|&gt;|&amp;lt;/i.test(value)) {
    return false
  }

  return true
}

// Получаем перевод из localStorage
function getSavedTranslation(key: string): string | null {
  try {
    const storageKey = `${STORAGE_PREFIX}${key}`
    const saved = localStorage.getItem(storageKey)

    if (saved === null) return null

    if (!isValidTranslation(saved)) {
      localStorage.removeItem(storageKey)
      return null
    }

    return saved
  } catch {
    return null
  }
}

// Сохраняем только корректные переводы
function saveTranslation(key: string, value: string) {
  try {
    localStorage.setItem(`${STORAGE_PREFIX}${key}`, value)
  } catch {
    // Если хранилище недоступно, сайт продолжит работать
  }
}

async function translateText(
  text: string,
  language: Language
): Promise<string> {
  if (language === 'ru' || !text.trim()) {
    return text
  }

  // Ручные исправления казахского имеют приоритет
  if (
    language === 'kk' &&
    Object.prototype.hasOwnProperty.call(kkOverrides, text)
  ) {
    return kkOverrides[text]!
  }

  const key = `${language}:${text}`

  // Проверяем общий кеш
  const cached = translationCache.get(key)

  if (cached !== undefined) {
    return cached
  }

  // Проверяем сохранённые переводы
  const saved = getSavedTranslation(key)

  if (saved !== null) {
    translationCache.set(key, saved)
    return saved
  }

  // Не повторяем неудачные запросы в текущей сессии
  if (failedRequests.has(key)) {
    return text
  }

  // Если запрос уже выполняется, используем его результат
  const existingRequest = pendingRequests.get(key)

  if (existingRequest) {
    return existingRequest
  }

  const request = (async (): Promise<string> => {
    try {
      // Ограничение размера запроса MyMemory
      if (new TextEncoder().encode(text).length > 500) {
        failedRequests.add(key)
        return text
      }

      const targetLanguage =
        language === 'zh' ? 'zh-CN' : language

      const params = new URLSearchParams({
        q: text,
        langpair: `ru|${targetLanguage}`
      })

      const response = await fetch(
        `https://api.mymemory.translated.net/get?${params.toString()}`
      )

      if (!response.ok) {
        failedRequests.add(key)
        return text
      }

      const data = await response.json()

      if (Number(data.responseStatus) !== 200) {
        failedRequests.add(key)
        return text
      }

      const translated = data.responseData?.translatedText

      // Защита от сломанных переводов
      if (!isValidTranslation(translated)) {
        failedRequests.add(key)
        return text
      }

      // Обновляем общий реактивный кеш
      translationCache.set(key, translated)

      // Сохраняем для следующих посещений
      saveTranslation(key, translated)

      return translated
    } catch (error) {
      console.warn('Translation error:', error)
      failedRequests.add(key)
      return text
    } finally {
      pendingRequests.delete(key)
    }
  })()

  pendingRequests.set(key, request)

  return request
}

export function useTranslate() {
  const language = inject<Ref<Language>>(
    'language',
    ref<Language>('ru')
  )

  // computed нужен, чтобы Vue отслеживал язык и изменения кеша
  const currentLanguage = computed(() => language.value)

  function tr(text: string): string {
    const lang = currentLanguage.value

    if (lang === 'ru' || !text.trim()) {
      return text
    }

    if (
      lang === 'kk' &&
      Object.prototype.hasOwnProperty.call(kkOverrides, text)
    ) {
      return kkOverrides[text]!
    }

    const key = `${lang}:${text}`

    // Реактивный кеш: при обновлении перерисуются все компоненты
    const cached = translationCache.get(key)

    if (cached !== undefined) {
      return cached
    }

    // Запускаем перевод, если его ещё нет
    if (!pendingRequests.has(key) && !failedRequests.has(key)) {
      void translateText(text, lang)
    }

    return text
  }

  return { tr, language }
}
