import { adminRequest } from './admin/api'

export interface PublicPartner {
  id: string
  name: string
  logo_url: string
  website_url: string | null
}

export interface ServerPartner extends PublicPartner {
  is_active: boolean
  sort_order: number
}

type PartnerPayload = Omit<ServerPartner, 'id'>

export async function loadPublicPartners(signal: AbortSignal): Promise<PublicPartner[]> {
  const response = await fetch('/api/partners', { signal })
  if (!response.ok) throw new Error(`HTTP ${response.status}`)
  const data: unknown = await response.json()
  if (!Array.isArray(data)) throw new Error('Invalid partner list')
  return data as PublicPartner[]
}

export function loadAdminPartners(): Promise<ServerPartner[]> {
  return adminRequest<ServerPartner[]>('/partners')
}

export function writePartner(partner: PartnerPayload, id?: string): Promise<ServerPartner> {
  return adminRequest<ServerPartner>(id ? `/partners/${encodeURIComponent(id)}` : '/partners', {
    method: id ? 'PUT' : 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(partner),
  })
}

export function deletePartner(id: string): Promise<void> {
  return adminRequest<void>(`/partners/${encodeURIComponent(id)}`, { method: 'DELETE' })
}

export async function uploadPartnerLogo(file: Blob): Promise<string> {
  const form = new FormData()
  form.append('file', file, file instanceof File ? file.name : 'logo.png')
  const data = await adminRequest<{ image_url: string }>('/uploads', { method: 'POST', body: form })
  return data.image_url
}

export interface Partner {
  id: string
  name: string
  website: string
  logo: string
  order: number
  visible: boolean
}

const STORAGE_KEY = 'forma-landing-partners-v1'
const CRM_KEY = 'forma-admin-partners-demo-v1'

const landingPartners = [
  ['BI Group', 'https://bi.group/'],
  ['Smart Point', 'https://smartpoint.kz/'],
  ['KPMG', 'https://www.kpmg.com/kz/'],
  ['Astana Hub', 'https://astanahub.com'],
  ['Samruk-Kazyna', 'https://www.sk.kz/'],
  ['KazMunayGas', 'https://www.kmg.kz/'],
  ['AlatauCity Bank', 'https://alataucitybank.kz/ru'],
  ['Spaces', 'https://spaces.com.kz/en/'],
] as const

export function partnerWebsite(value: string): string {
  const input = value.trim()
  if (!/^https?:\/\//i.test(input)) return ''

  try {
    const url = new URL(input)
    return url.username || url.password ? '' : url.href
  } catch {
    return ''
  }
}

export const logoTypes = ['image/png', 'image/jpeg', 'image/webp']
export const logoSizeLimit = 5 * 1024 * 1024

function isPartnerLogo(value: string): boolean {
  return [...logoTypes, 'image/svg+xml'].some(type => value.startsWith(`data:${type};base64,`))
}

export function sortPartners(partners: readonly Partner[]): Partner[] {
  return [...partners].sort((a, b) => a.order - b.order)
}

function defaults(): Partner[] {
  return landingPartners.map(([name, website], index) => ({
    id: `landing-${index + 1}`,
    name,
    website,
    logo: '',
    order: (index + 1) * 10,
    visible: true,
  }))
}

function parseList(raw: string): unknown[] {
  const value: unknown = JSON.parse(raw)
  if (!Array.isArray(value)) throw new Error('Invalid partner list')
  return value
}

function normalizePartner(value: unknown): Partner {
  if (!value || typeof value !== 'object') throw new Error('Invalid partner')

  const { id, name, website, logo, order, visible } = value as Partial<Partner>
  if (
    typeof id !== 'string' || !id ||
    typeof name !== 'string' || !name.trim() ||
    typeof website !== 'string' || (website && !partnerWebsite(website)) ||
    typeof logo !== 'string' || (logo && !isPartnerLogo(logo)) ||
    typeof order !== 'number' || !Number.isSafeInteger(order) || order < 0 ||
    typeof visible !== 'boolean' || (visible && !website)
  ) {
    throw new Error('Invalid partner fields')
  }
  return { id, name, website, logo, order, visible }
}

export function readLocalPartners(): Partner[] {
  const raw = window.localStorage.getItem(STORAGE_KEY)
  if (raw !== null) return parseList(raw).map(normalizePartner)

  const partners = defaults()
  const legacy = window.localStorage.getItem(CRM_KEY)
  if (legacy === null) return partners

  const names = new Set(partners.map(partner => partner.name.toLowerCase()))
  for (const [index, entry] of parseList(legacy).entries()) {
    if (!entry || typeof entry !== 'object') continue
    const { name } = entry as { name?: unknown }
    if (typeof name !== 'string' || !name.trim() || names.has(name.trim().toLowerCase())) continue
    partners.push({
      id: `crm-${index}`,
      name: name.trim(),
      website: '',
      logo: '',
      order: (partners.length + 1) * 10,
      visible: false,
    })
    names.add(name.trim().toLowerCase())
  }
  return partners
}
