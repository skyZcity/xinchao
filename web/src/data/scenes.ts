export interface Scene {
  key: string
  icon: string
  name: string
  desc: string
  color: string
  group: string
  difficulty: number
  duration: string
  keywords: { vi: string; ja: string; en: string }[]
}

export interface SceneGroup {
  key: string
  label: string
  icon: string
}

export const SCENE_GROUPS: SceneGroup[] = [
  { key: 'all', label: '全部场景', icon: '' },
  { key: 'basic', label: '基础日常', icon: '' },
  { key: 'travel', label: '出行交通', icon: '' },
  { key: 'social', label: '社交职场', icon: '' },
  { key: 'education', label: '学习教育', icon: '' },
  { key: 'special', label: '生活办事', icon: '' },
]

export const scenes: Scene[] = [
  // 基础生活 (basic)
  {
    key: 'daily', icon: '💬', name: '日常问候', desc: '问候、购物、交通、天气问答',
    color: '#F97316', group: 'basic', difficulty: 1, duration: '10-15分钟',
    keywords: [
      { vi: 'Xin chào', ja: 'こんにちは', en: 'Hello' },
      { vi: 'Cảm ơn', ja: 'ありがとう', en: 'Thank you' },
      { vi: 'Xin lỗi', ja: 'すみません', en: 'Excuse me' },
    ],
  },
  {
    key: 'dining', icon: '🍽️', name: '餐厅点餐', desc: '餐厅点单、食物喜好、评价买单',
    color: '#F97316', group: 'basic', difficulty: 1, duration: '10-15分钟',
    keywords: [
      { vi: 'Món này', ja: 'これ', en: 'This one' },
      { vi: 'Bao nhiêu tiền', ja: 'いくらですか', en: 'How much' },
      { vi: 'Tính tiền', ja: 'お会計', en: 'Check please' },
    ],
  },
  {
    key: 'market', icon: '🛒', name: '菜市采购', desc: '挑选菜品、询问价格与议价',
    color: '#F97316', group: 'basic', difficulty: 2, duration: '10-15分钟',
    keywords: [
      { vi: 'Rau củ', ja: '野菜', en: 'Vegetables' },
      { vi: 'Đắt quá', ja: '高すぎます', en: 'Too expensive' },
      { vi: 'Rẻ hơn', ja: 'もっと安く', en: 'Cheaper' },
    ],
  },
  {
    key: 'beauty', icon: '✂️', name: '美容美发', desc: '发型选择、护肤美甲需求沟通',
    color: '#F97316', group: 'basic', difficulty: 2, duration: '10-15分钟',
    keywords: [
      { vi: 'Cắt tóc', ja: 'カット', en: 'Haircut' },
      { vi: 'Gội đầu', ja: 'シャンプー', en: 'Shampoo' },
      { vi: 'Màu này', ja: 'この色', en: 'This color' },
    ],
  },
  {
    key: 'neighbor', icon: '🏡', name: '邻里交流', desc: '邻里打招呼、物品借用与社区沟通',
    color: '#F97316', group: 'basic', difficulty: 1, duration: '10-15分钟',
    keywords: [
      { vi: 'Nhà bên', ja: 'お隣', en: 'Neighbor' },
      { vi: 'Cho mượn', ja: '貸して', en: 'Lend me' },
      { vi: 'Cộng đồng', ja: 'コミュニティ', en: 'Community' },
    ],
  },

  // 出行交通 (travel)
  {
    key: 'travel', icon: '✈️', name: '旅游出行', desc: '机场、酒店登记、问路与购物',
    color: '#F97316', group: 'travel', difficulty: 2, duration: '15-20分钟',
    keywords: [
      { vi: 'Sân bay', ja: '空港', en: 'Airport' },
      { vi: 'Khách sạn', ja: 'ホテル', en: 'Hotel' },
      { vi: 'Đường đi', ja: '道', en: 'Road' },
    ],
  },
  {
    key: 'airport', icon: '🛃', name: '机场通关', desc: '海关通关、行李托运与登机',
    color: '#F97316', group: 'travel', difficulty: 3, duration: '10-15分钟',
    keywords: [
      { vi: 'Hộ chiếu', ja: 'パスポート', en: 'Passport' },
      { vi: 'Hành lý', ja: '荷物', en: 'Luggage' },
      { vi: 'Cửa khẩu', ja: '税関', en: 'Customs' },
    ],
  },
  {
    key: 'taxi', icon: '🚕', name: '打车出行', desc: '网约车叫车、路线导航与付费',
    color: '#F97316', group: 'travel', difficulty: 1, duration: '10-15分钟',
    keywords: [
      { vi: 'Xe ôm', ja: 'タクシー', en: 'Taxi' },
      { vi: 'Đi đâu', ja: 'どこへ', en: 'Where to' },
      { vi: 'Bao xa', ja: 'どのくらい遠い', en: 'How far' },
    ],
  },
  {
    key: 'hotel', icon: '🏨', name: '酒店入住', desc: '办理入住退房与酒店设施咨询',
    color: '#F97316', group: 'travel', difficulty: 2, duration: '10-15分钟',
    keywords: [
      { vi: 'Phòng ngủ', ja: '部屋', en: 'Room' },
      { vi: 'Check-in', ja: 'チェックイン', en: 'Check-in' },
      { vi: 'Tiện nghi', ja: '設備', en: 'Amenities' },
    ],
  },
  {
    key: 'post', icon: '📦', name: '邮局寄送', desc: '包裹寄送、快递查询与汇款办事',
    color: '#F97316', group: 'travel', difficulty: 2, duration: '10-15分钟',
    keywords: [
      { vi: 'Gửi hàng', ja: '荷物を送る', en: 'Send package' },
      { vi: 'Bưu điện', ja: '郵便局', en: 'Post office' },
      { vi: 'Chuyển phát', ja: '宅配', en: 'Delivery' },
    ],
  },

  // 社交情感 (social)
  {
    key: 'dating', icon: '💬', name: '日常社交', desc: '朋友交友、日常聊天与表达交流',
    color: '#F97316', group: 'social', difficulty: 2, duration: '15-20分钟',
    keywords: [
      { vi: 'Yêu thương', ja: '愛', en: 'Love' },
      { vi: 'Hẹn hò', ja: 'デート', en: 'Date' },
      { vi: 'Tình cảm', ja: '気持ち', en: 'Feelings' },
    ],
  },
  {
    key: 'business', icon: '💼', name: '商务职场', desc: '工作会议、商务谈判与邮件沟通',
    color: '#F97316', group: 'social', difficulty: 4, duration: '15-20分钟',
    keywords: [
      { vi: 'Cuộc họp', ja: '会議', en: 'Meeting' },
      { vi: 'Hợp đồng', ja: '契約', en: 'Contract' },
      { vi: 'Ký tên', ja: '署名', en: 'Sign' },
    ],
  },
  {
    key: 'gym', icon: '🏃', name: '健身运动', desc: '健身房课程、器材指导与健康计划',
    color: '#F97316', group: 'social', difficulty: 3, duration: '10-15分钟',
    keywords: [
      { vi: 'Tập gym', ja: 'ジム', en: 'Gym' },
      { vi: 'Cơ bắp', ja: '筋肉', en: 'Muscle' },
      { vi: 'Protein', ja: 'プロテイン', en: 'Protein' },
    ],
  },

  // 学习教育 (education)
  {
    key: 'study', icon: '📖', name: '校园留学', desc: '课堂听讲、学术论文与校园生活',
    color: '#F97316', group: 'education', difficulty: 3, duration: '15-20分钟',
    keywords: [
      { vi: 'Trường học', ja: '学校', en: 'School' },
      { vi: 'Bài tập', ja: '宿題', en: 'Homework' },
      { vi: 'Thi cử', ja: '試験', en: 'Exam' },
    ],
  },
  {
    key: 'school', icon: '🎓', name: '家校沟通', desc: '孩子学业表现沟通与老师访谈',
    color: '#F97316', group: 'education', difficulty: 3, duration: '10-15分钟',
    keywords: [
      { vi: 'Con em', ja: 'お子様', en: 'Child' },
      { vi: 'Giáo viên', ja: '先生', en: 'Teacher' },
      { vi: 'Học lực', ja: '成績', en: 'Grades' },
    ],
  },
  {
    key: 'legal', icon: '📜', name: '法律咨询', desc: '法律常识咨询、契约与签证文件',
    color: '#F97316', group: 'education', difficulty: 5, duration: '15-20分钟',
    keywords: [
      { vi: 'Pháp luật', ja: '法律', en: 'Law' },
      { vi: 'Visa', ja: 'ビザ', en: 'Visa' },
      { vi: 'Giấy tờ', ja: '書類', en: 'Documents' },
    ],
  },

  // 特殊场景 (special)
  {
    key: 'hospital', icon: '🏥', name: '医院就医', desc: '病情症状描述、挂号及取药就医',
    color: '#F97316', group: 'special', difficulty: 3, duration: '15-20分钟',
    keywords: [
      { vi: 'Bệnh viện', ja: '病院', en: 'Hospital' },
      { vi: 'Đau đầu', ja: '頭痛', en: 'Headache' },
      { vi: 'Thuốc men', ja: '薬', en: 'Medicine' },
    ],
  },
  {
    key: 'bank', icon: '🏦', name: '银行办事', desc: '银行开户、转账汇款与货币兑换',
    color: '#F97316', group: 'special', difficulty: 3, duration: '10-15分钟',
    keywords: [
      { vi: 'Ngân hàng', ja: '銀行', en: 'Bank' },
      { vi: 'Chuyển tiền', ja: '振込', en: 'Transfer' },
      { vi: 'Tỷ giá', ja: '為替レート', en: 'Exchange rate' },
    ],
  },
  {
    key: 'emergency', icon: '🚨', name: '紧急求助', desc: '紧急报警求助、急救与突发应对',
    color: '#F97316', group: 'special', difficulty: 4, duration: '10-15分钟',
    keywords: [
      { vi: 'Cấp cứu', ja: '救急', en: 'Emergency' },
      { vi: 'Cảnh sát', ja: '警察', en: 'Police' },
      { vi: 'Giúp đỡ', ja: '助けて', en: 'Help' },
    ],
  },
  {
    key: 'pet', icon: '🐾', name: '宠物诊疗', desc: '宠物症状咨询、疫苗接种与护理',
    color: '#F97316', group: 'special', difficulty: 3, duration: '10-15分钟',
    keywords: [
      { vi: 'Thú cưng', ja: 'ペット', en: 'Pet' },
      { vi: 'Tiêm phòng', ja: '予防接種', en: 'Vaccination' },
      { vi: 'Khám bệnh', ja: '診察', en: 'Checkup' },
    ],
  },
]

export function getSceneByKey(key: string): Scene | undefined {
  return scenes.find(s => s.key === key)
}

export function getScenesByGroup(group: string): Scene[] {
  if (group === 'all') return scenes
  return scenes.filter(s => s.group === group)
}

export function getDifficultyStars(d: number): string {
  const levels = ['初级', '基础', '进阶', '中高级', '专业']
  return `L${d} · ${levels[d - 1] || '入门'}`
}
