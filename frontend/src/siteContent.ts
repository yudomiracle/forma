import { inject, type ComputedRef } from 'vue'
import { translations, type Language } from './i18n/translations'

export const contentSections = [
  { id: 'hero', label: 'Главный экран', fields: {
    label: 'Надзаголовок', title: 'Заголовок', description: 'Описание',
    button: 'Текст кнопки', link: 'Ссылка кнопки', image: 'Изображение', alt: 'Alt-текст изображения',
  } },
  { id: 'categories', label: 'Категории мебели', fields: { title: 'Заголовок', button: 'Текст кнопки' } },
  { id: 'about', label: 'О компании', fields: { title: 'Заголовок', description: 'Описание', image: 'Изображение', alt: 'Alt-текст изображения', stat1: 'Подпись первой цифры', stat2: 'Подпись второй цифры', stat3: 'Подпись третьей цифры', stat4: 'Подпись четвёртой цифры' } },
  { id: 'benefits', label: 'Преимущества', fields: { title: 'Заголовок', ...Object.fromEntries(Array.from({ length: 6 }, (_, i) => [
    ['title' + i, 'Преимущество ' + (i + 1)], ['description' + i, 'Описание ' + (i + 1)],
  ]).flat()) } },
  { id: 'projects', label: 'Проекты', fields: { title: 'Заголовок', description: 'Описание', image: 'Изображение', alt: 'Alt-текст изображения' } },
  { id: 'partners', label: 'Партнёры', fields: { title: 'Заголовок' } },
  { id: 'contacts', label: 'Контакты и футер', fields: { title: 'Заголовок', address: 'Адрес', hours: 'Часы работы', phone: 'Телефон', email: 'Email', instagram: 'Instagram', telegram: 'Telegram', footer: 'Описание в подвале' } },
] as const

export type ContentSection = typeof contentSections[number]['id']
export type PageContent = Partial<Record<ContentSection | 'seo', Record<string, string>>>
export type SiteContent = Partial<Record<Language, PageContent>>
export const contentDraftKey = 'forma-site-content-draft-v1'

export function defaultContent(lang: Language): PageContent {
  const t = translations[lang]
  return {
    hero: { label: t.hero.label, title: t.hero.title, description: t.hero.description, button: t.hero.products, link: '#our-products', image: '/images/hero-image.png' },
    categories: { title: t.categories.title, button: t.categories.request },
    about: { title: t.about.title, description: t.about.description, image: '/images/workstations.png', alt: t.about.imageAlt, ...Object.fromEntries(t.about.stats.map((label, i) => ['stat' + (i + 1), label])) },
    benefits: { title: t.benefits.title, ...Object.fromEntries(t.benefits.items.flatMap((item, i) => [['title' + i, item.title], ['description' + i, item.description]])) },
    contacts: { phone: '+7 727 000 00 00', email: 'info@forma.kz' },
  }
}

export function usePageContent() {
  const content = inject<ComputedRef<PageContent>>('pageContent')
  return (section: keyof PageContent, field: string, fallback = '') =>
    content?.value[section]?.[field] || fallback
}

export function safeContentLink(value: string, fallback = '') {
  const link = value.trim()
  return /^(?:https?:\/\/|#[\w-]+$|\/(?![\/\\]))/i.test(link) && !/[\u0000-\u0020\\]/.test(link) ? link : fallback
}
