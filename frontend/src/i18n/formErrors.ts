
import type { Language } from './translations'

type ErrorKey =
  | 'required'
  | 'too_short'
  | 'too_long'
  | 'invalid_format'
  | 'out_of_range'
  | 'consent_required'
  | 'not_found'
  | 'invalid_transition'
  | 'too_many_requests'
  | 'server_error'
  | 'network_error'
  | 'validation_error'
  | 'success'

const messages: Record<Language, Record<ErrorKey, string>> = {
  ru: {
    required: 'Заполните обязательные поля.',
    too_short: 'Введено слишком мало символов.',
    too_long: 'Превышена допустимая длина.',
    invalid_format: 'Неверный формат данных.',
    out_of_range: 'Значение выходит за допустимые пределы.',
    consent_required: 'Необходимо согласие на обработку данных.',
    not_found: 'Выбранный товар недоступен.',
    invalid_transition: 'Недопустимое действие.',
    too_many_requests: 'Слишком много заявок. Попробуйте позже.',
    server_error: 'Ошибка сервера. Попробуйте позже.',
    network_error: 'Нет соединения с сервером.',
    validation_error: 'Проверьте правильность заполнения формы.',
    success: 'Заявка успешно отправлена!'
  },

  kk: {
    required: 'Міндетті өрістерді толтырыңыз.',
    too_short: 'Таңбалар саны жеткіліксіз.',
    too_long: 'Рұқсат етілген таңбалар саны асып кетті.',
    invalid_format: 'Деректер форматы дұрыс емес.',
    out_of_range: 'Мән рұқсат етілген шектен тыс.',
    consent_required: 'Дербес деректерді өңдеуге келісім қажет.',
    not_found: 'Таңдалған тауар қолжетімсіз.',
    invalid_transition: 'Бұл әрекетке рұқсат етілмейді.',
    too_many_requests: 'Өтінімдер тым көп. Кейінірек қайталап көріңіз.',
    server_error: 'Сервер қатесі. Кейінірек қайталап көріңіз.',
    network_error: 'Сервермен байланыс жоқ.',
    validation_error: 'Нысанның дұрыс толтырылғанын тексеріңіз.',
    success: 'Өтінім сәтті жіберілді!'
  },

  en: {
    required: 'Please fill in the required fields.',
    too_short: 'The value is too short.',
    too_long: 'The value is too long.',
    invalid_format: 'Invalid format.',
    out_of_range: 'The value is outside the allowed range.',
    consent_required: 'You must consent to personal data processing.',
    not_found: 'The selected product is unavailable.',
    invalid_transition: 'This action is not allowed.',
    too_many_requests: 'Too many requests. Please try again later.',
    server_error: 'Server error. Please try again later.',
    network_error: 'Cannot connect to the server.',
    validation_error: 'Please check the form fields.',
    success: 'Your request has been submitted!'
  },

  zh: {
    required: '请填写必填字段。',
    too_short: '输入内容太短。',
    too_long: '输入内容超过允许的长度。',
    invalid_format: '数据格式不正确。',
    out_of_range: '数值超出允许范围。',
    consent_required: '请同意处理个人信息。',
    not_found: '所选商品暂不可用。',
    invalid_transition: '不允许执行此操作。',
    too_many_requests: '提交过于频繁，请稍后重试。',
    server_error: '服务器错误，请稍后重试。',
    network_error: '无法连接服务器。',
    validation_error: '请检查表单填写内容。',
    success: '您的申请已成功提交！'
  }
}

export function getFormError(
  language: Language,
  code: string
): string {
  const key = code as ErrorKey

  return messages[language][key] ??
    messages[language].validation_error
}

export function getFormSuccess(
  language: Language,
  number: number
): string {
  const prefix: Record<Language, string> = {
    ru: `Заявка №${number} успешно отправлена!`,
    kk: `№${number} өтінім сәтті жіберілді!`,
    en: `Request #${number} submitted successfully!`,
    zh: `申请编号 ${number} 已成功提交！`
  }

  return prefix[language]
}
