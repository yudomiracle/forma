
export type Language = 'ru' | 'kk' | 'en' | 'zh'

export const translations = {
  ru: {
    nav: {
      about: 'О компании',
      products: 'Товары',
      partners: 'Партнёры',
      contacts: 'Контакты',
      search: 'Поиск',
      request: 'Оставить заявку'
    },
    hero: {
      label: 'OFFICE FURNITURE',
      title: 'Мебель для офиса,\nв котором хочется\nработать',
      description:
        'Современные решения для рабочих пространств — от отдельных рабочих мест до комплексного оснащения офиса.',
      products: 'Смотреть товары',
      request: 'Оставить заявку'
    },
    categories: {
        title: 'Категории товаров',
        request: 'Оставить заявку',
        items: [
            'Кабинет руководителей',
            'Рабочие места',
            'Офисные кресла',
            'Переговорные',
            'Мягкая мебель',
            'Системы хранения'
        ]
        },
    about: {
        title: 'Создаём пространства, которые работают на ваш бизнес',
        description: 'Мы поставляем современную офисную мебель для корпоративных офисов, коворкингов, переговорных зон и ресепшен-площадок по всему Казахстану. Каждый проект — индивидуальный подход, проверенные материалы и профессиональный монтаж «под ключ».',
        imageAlt: 'Современный офис FORMA',
        stats: [
            'лет опыта',
            'реализованных проектов',
            'довольных клиентов',
            'вариантов мебели'
        ]
        },

  },

  kk: {
    nav: {
      about: 'Компания туралы',
      products: 'Тауарлар',
      partners: 'Серіктестер',
      contacts: 'Байланыс',
      search: 'Іздеу',
      request: 'Өтінім қалдыру'
    },
    hero: {
      label: 'КЕҢСЕ ЖИҺАЗЫ',
      title: 'Жұмыс істеуге\nыңғайлы кеңсеге\nарналған жиһаз',
      description:
        'Жұмыс кеңістігіне арналған заманауи шешімдер — жеке жұмыс орындарынан кеңсені толық жабдықтауға дейін.',
      products: 'Тауарларды көру',
      request: 'Өтінім қалдыру'
    },
    categories: {
        title: 'Тауар санаттары',
        request: 'Өтінім қалдыру',
        items: [
            'Басшылар кабинеттері',
            'Жұмыс орындары',
            'Кеңсе креслолары',
            'Келіссөз бөлмелері',
            'Жұмсақ жиһаз',
            'Сақтау жүйелері'
        ]
        },
    about: {
        title: 'Бизнесіңіздің дамуына қызмет ететін кеңістіктер жасаймыз',
        description: 'Біз Қазақстан бойынша корпоративтік кеңселерге, коворкингтерге, келіссөз аймақтарына және қабылдау орындарына заманауи кеңсе жиһазын жеткіземіз. Әр жобаға жеке көзқарас, тексерілген материалдар және толық кәсіби монтаж ұсынамыз.',
        imageAlt: 'FORMA заманауи кеңсесі',
        stats: [
            'жылдық тәжірибе',
            'іске асырылған жоба',
            'риза клиент',
            'жиһаз нұсқасы'
        ]
        },

  },

  en: {
    nav: {
      about: 'About us',
      products: 'Products',
      partners: 'Partners',
      contacts: 'Contacts',
      search: 'Search',
      request: 'Send a request'
    },
    hero: {
      label: 'OFFICE FURNITURE',
      title: 'Office furniture\nthat makes work\nenjoyable',
      description:
        'Modern workspace solutions — from individual workstations to complete office furnishing.',
      products: 'View products',
      request: 'Send a request'
    },
    categories: {
        title: 'Product categories',
        request: 'Send a request',
        items: [
            'Executive offices',
            'Workstations',
            'Office chairs',
            'Meeting rooms',
            'Lounge furniture',
            'Storage systems'
        ]
        },
    about: {
        title: 'Creating spaces that work for your business',
        description: 'We supply modern office furniture for corporate offices, coworking spaces, meeting areas, and reception spaces throughout Kazakhstan. Every project receives a tailored approach, reliable materials, and professional turnkey installation.',
        imageAlt: 'Modern FORMA office',
        stats: [
            'years of experience',
            'completed projects',
            'satisfied clients',
            'furniture options'
        ]
        },

  },

  zh: {
    nav: {
      about: '关于我们',
      products: '产品',
      partners: '合作伙伴',
      contacts: '联系方式',
      search: '搜索',
      request: '提交申请'
    },
    hero: {
      label: '办公家具',
      title: '打造令人愉悦的\n办公空间',
      description:
        '现代办公空间解决方案，从独立工位到完整的办公室家具配置。',
      products: '查看产品',
      request: '提交申请'
    },
    categories: {
        title: '产品类别',
        request: '提交申请',
        items: [
            '高管办公室',
            '办公工位',
            '办公椅',
            '会议室家具',
            '软体家具',
            '储物系统'
        ]
        },
    about: {
        title: '打造助力企业发展的办公空间',
        description: '我们为哈萨克斯坦各地的企业办公室、共享办公空间、会议区和接待区提供现代办公家具。每个项目均采用个性化方案、可靠材料，并提供专业的一站式安装服务。',
        imageAlt: 'FORMA现代办公空间',
        stats: [
            '年行业经验',
            '已完成项目',
            '满意客户',
            '家具选择'
        ]
        },

  }
} as const

