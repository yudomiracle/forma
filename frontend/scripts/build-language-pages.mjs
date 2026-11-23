import { mkdir, readFile, writeFile } from 'node:fs/promises'
import { siteCopy } from '../src/i18n/siteCopy.ts'
import { translations } from '../src/i18n/translations.ts'

const directory = new URL('../dist/', import.meta.url)
const index = new URL('index.html', directory)
const template = await readFile(index, 'utf8')
const publicOrigin = process.env.FORMA_PUBLIC_URL
  ? new URL(process.env.FORMA_PUBLIC_URL).origin
  : ''
const languages = Object.keys(siteCopy)
const ogLocales = { ru: 'ru_KZ', kk: 'kk_KZ', en: 'en_US', zh: 'zh_CN' }

function escape(value) {
  return String(value).replaceAll('&', '&amp;').replaceAll('"', '&quot;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
}

async function writePage(language, privacy = false, destination = language) {
  const copy = siteCopy[language]
  const title = privacy ? copy.privacy + ' · FORMA' : copy.title
  const description = privacy ? copy.data : translations[language].hero.description
  const suffix = privacy ? '/privacy' : ''
  const url = code => publicOrigin + '/' + code + suffix
  const head = [
    '<title>' + escape(title) + '</title>',
    '<meta name="description" content="' + escape(description) + '">',
    '<meta property="og:type" content="website">',
    '<meta property="og:locale" content="' + ogLocales[language] + '">',
    '<meta property="og:title" content="' + escape(title) + '">',
    '<meta property="og:description" content="' + escape(description) + '">',
    ...languages.map(code => '<link rel="alternate" hreflang="' + code + '" href="' + escape(url(code)) + '">'),
    '<link rel="alternate" hreflang="x-default" href="' + escape(url('ru')) + '">',
  ]
  if (publicOrigin) {
    head.push('<link rel="canonical" href="' + escape(url(language)) + '">',
      '<meta property="og:url" content="' + escape(url(language)) + '">')
  }
  if (privacy) head.push('<meta name="robots" content="noindex">')
  const html = template.replace(/<html lang="[^"]*">/, '<html lang="' + (language === 'zh' ? 'zh-Hans' : language) + '">')
    .replace(/<title>[^<]*<\/title>/, () => head.join('\n    '))
  const folder = new URL(destination ? destination + '/' : './', directory)
  await mkdir(folder, { recursive: true })
  await writeFile(new URL('index.html', folder), html)
}

for (const language of languages) {
  await writePage(language)
  await writePage(language, true, language + '/privacy')
}
await writePage('ru', false, '')
await writePage('ru', true, 'privacy')
