package scene

type Keyword struct {
	Vi string `json:"vi"`
	Ja string `json:"ja"`
	En string `json:"en"`
	Zh string `json:"zh"`
}

type Scene struct {
	Key         string    `json:"key"`
	Icon        string    `json:"icon"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Group       string    `json:"group"`
	Difficulty  int       `json:"difficulty"`
	Duration    string    `json:"duration"`
	Keywords    []Keyword `json:"keywords"`
}

var catalog = []Scene{
	{Key: "daily", Icon: "🏠", Name: "日常", Description: "问候、购物、交通、天气", Group: "basic", Difficulty: 1, Duration: "10-15分钟", Keywords: []Keyword{{"Xin chào", "こんにちは", "Hello", "你好"}, {"Cảm ơn", "ありがとう", "Thank you", "谢谢"}}},
	{Key: "dining", Icon: "🍜", Name: "点餐", Description: "餐厅点单、评价、买单", Group: "basic", Difficulty: 1, Duration: "10-15分钟", Keywords: []Keyword{{"Món này", "これ", "This one", "这个"}, {"Tính tiền", "お会計", "Check please", "请结账"}}},
	{Key: "market", Icon: "🥬", Name: "菜市场", Description: "买菜、问价、讨价还价", Group: "basic", Difficulty: 2, Duration: "10-15分钟", Keywords: []Keyword{{"Đắt quá", "高すぎます", "Too expensive", "太贵了"}}},
	{Key: "beauty", Icon: "💇", Name: "美容美发", Description: "发型、护肤、美甲", Group: "basic", Difficulty: 2, Duration: "10-15分钟", Keywords: []Keyword{{"Cắt tóc", "カット", "Haircut", "剪头发"}}},
	{Key: "neighbor", Icon: "🏘️", Name: "邻里相处", Description: "打招呼、借东西、社区", Group: "basic", Difficulty: 1, Duration: "10-15分钟", Keywords: []Keyword{{"Nhà bên", "お隣", "Neighbor", "邻居"}}},
	{Key: "travel", Icon: "✈️", Name: "旅游", Description: "机场、酒店、问路、购物", Group: "travel", Difficulty: 2, Duration: "15-20分钟", Keywords: []Keyword{{"Sân bay", "空港", "Airport", "机场"}}},
	{Key: "airport", Icon: "🛂", Name: "机场通关", Description: "通关、行李、登机", Group: "travel", Difficulty: 3, Duration: "10-15分钟", Keywords: []Keyword{{"Hộ chiếu", "パスポート", "Passport", "护照"}}},
	{Key: "taxi", Icon: "🚕", Name: "打车出行", Description: "叫车、导航、付费", Group: "travel", Difficulty: 1, Duration: "10-15分钟", Keywords: []Keyword{{"Đi đâu", "どこへ", "Where to", "去哪里"}}},
	{Key: "hotel", Icon: "🏨", Name: "酒店入住", Description: "入住、退房、设施咨询", Group: "travel", Difficulty: 2, Duration: "10-15分钟", Keywords: []Keyword{{"Phòng ngủ", "部屋", "Room", "房间"}}},
	{Key: "post", Icon: "📮", Name: "邮局寄送", Description: "寄包裹、快递、汇款", Group: "travel", Difficulty: 2, Duration: "10-15分钟", Keywords: []Keyword{{"Gửi hàng", "荷物を送る", "Send package", "寄包裹"}}},
	{Key: "dating", Icon: "❤️", Name: "恋爱聊天", Description: "交友、约会、表达情感", Group: "social", Difficulty: 2, Duration: "15-20分钟", Keywords: []Keyword{{"Hẹn hò", "デート", "Date", "约会"}}},
	{Key: "business", Icon: "💼", Name: "商务", Description: "会议、谈判、邮件、社交", Group: "social", Difficulty: 4, Duration: "15-20分钟", Keywords: []Keyword{{"Cuộc họp", "会議", "Meeting", "会议"}}},
	{Key: "gym", Icon: "🏋️", Name: "健身房", Description: "器械、课程、饮食计划", Group: "social", Difficulty: 3, Duration: "10-15分钟", Keywords: []Keyword{{"Tập gym", "ジム", "Gym", "健身"}}},
	{Key: "study", Icon: "📖", Name: "留学", Description: "课堂、论文、校园生活", Group: "education", Difficulty: 3, Duration: "15-20分钟", Keywords: []Keyword{{"Trường học", "学校", "School", "学校"}}},
	{Key: "school", Icon: "👨‍👩‍👧", Name: "家长会", Description: "孩子表现、老师沟通", Group: "education", Difficulty: 3, Duration: "10-15分钟", Keywords: []Keyword{{"Giáo viên", "先生", "Teacher", "老师"}}},
	{Key: "legal", Icon: "⚖️", Name: "法律咨询", Description: "法律问题、文件、签证", Group: "education", Difficulty: 5, Duration: "15-20分钟", Keywords: []Keyword{{"Pháp luật", "法律", "Law", "法律"}}},
	{Key: "hospital", Icon: "🏥", Name: "医院就医", Description: "症状描述、挂号、取药", Group: "special", Difficulty: 3, Duration: "15-20分钟", Keywords: []Keyword{{"Bệnh viện", "病院", "Hospital", "医院"}}},
	{Key: "bank", Icon: "🏦", Name: "银行办事", Description: "开户、转账、换汇", Group: "special", Difficulty: 3, Duration: "10-15分钟", Keywords: []Keyword{{"Ngân hàng", "銀行", "Bank", "银行"}}},
	{Key: "emergency", Icon: "🚨", Name: "紧急求助", Description: "报警、急救、求助", Group: "special", Difficulty: 4, Duration: "10-15分钟", Keywords: []Keyword{{"Giúp đỡ", "助けて", "Help", "救命"}}},
	{Key: "pet", Icon: "🐾", Name: "宠物医院", Description: "宠物症状、疫苗、护理", Group: "special", Difficulty: 3, Duration: "10-15分钟", Keywords: []Keyword{{"Thú cưng", "ペット", "Pet", "宠物"}}},
}

// sceneByKey indexes the catalog by scene key so Get is an O(1) map lookup
// instead of a linear scan on every chat-send validation. Built once at init.
var sceneByKey map[string]Scene

func init() {
	m := make(map[string]Scene, len(catalog))
	for _, item := range catalog {
		m[item.Key] = item
	}
	sceneByKey = m
}

// List returns all scenes, optionally filtered by group. The returned slice
// is read-only static data — callers must not mutate it.
func List(group string) []Scene {
	if group == "" || group == "all" {
		return catalog
	}
	var result []Scene
	for _, item := range catalog {
		if item.Group == group {
			result = append(result, item)
		}
	}
	return result
}

// Get returns a single scene by key.
func Get(key string) (Scene, bool) {
	s, ok := sceneByKey[key]
	return s, ok
}
