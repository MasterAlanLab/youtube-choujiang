package model

type Error struct {
	Status int
	Key    string
}

func (e *Error) Error() string { return e.Key }

func Fail(status int, key string) *Error { return &Error{Status: status, Key: key} }

var messages = map[string][2]string{
	"ok":                 {"Success", "操作成功"},
	"internal":           {"An internal error occurred.", "系统暂时无法完成请求，请重试。"},
	"invalid":            {"Check the submitted fields.", "请检查填写的内容。"},
	"badDates":           {"Check the activity and claim dates.", "请检查活动时间及领奖截止时间。"},
	"badVideo":           {"Enter a valid YouTube video URL or ID.", "请输入有效的 YouTube 视频链接或 ID。"},
	"invalidPrize":       {"Select an enabled prize for each award.", "请为每个奖项选择已启用且有效的奖品。"},
	"notFound":           {"This item could not be found.", "找不到这条记录。"},
	"unauthenticated":    {"Please sign in.", "请先登录。"},
	"forbidden":          {"You do not have access to this action.", "当前账号无权执行此操作。"},
	"adminOnly":          {"This Google account is not authorized to access the admin area.", "该 Google 账号无权访问管理后台，请使用管理员账号。"},
	"googleDenied":       {"Google sign-in could not be verified. Please try again.", "Google 登录验证失败，请重新登录。"},
	"googleConfig":       {"Google sign-in is unavailable. Contact the administrator.", "Google 登录暂不可用，请联系管理员。"},
	"duplicate":          {"An item with this identifier already exists.", "该标识已被使用。"},
	"rate":               {"Too many requests. Please try again shortly.", "请求过于频繁，请稍后再试。"},
	"tooLarge":           {"The submitted content is too large.", "提交内容过大。"},
	"stage":              {"This action is unavailable in the current activity state.", "当前活动状态无法执行这项操作。"},
	"noStock":            {"There is insufficient eligible prize inventory.", "可用奖品库存不足。"},
	"noCandidates":       {"There are not enough eligible participants.", "符合条件的候选人不足。"},
	"needsSync":          {"Complete a fresh comment sync after the activity closes.", "请在活动截止后成功完成一次评论同步。"},
	"youtubeConfig":      {"The YouTube API key is missing.", "请先配置 YouTube API Key。"},
	"oauthConfig":        {"YouTube verification is unavailable. Contact the organizer.", "YouTube 身份验证暂不可用，请联系主办方。"},
	"oauthState":         {"This verification session has expired. Start again.", "授权会话已过期，请重新验证。"},
	"oauthDenied":        {"YouTube authorization was not completed.", "YouTube 授权未完成。"},
	"oauthChannel":       {"No accessible YouTube channel was returned. Select the channel you entered with.", "没有找到可用的 YouTube 频道，请选择参与抽奖时使用的频道。"},
	"youtubeUnavailable": {"The YouTube video or comments are unavailable.", "无法访问 YouTube 视频或评论。"},
	"youtubeQuota":       {"The YouTube API quota has been reached.", "YouTube API 配额已用完，请稍后重试。"},
	"syncInterrupted":    {"Comment sync was interrupted. Start a new sync.", "评论同步已中断，请重新同步。"},
	"expired":            {"The claim deadline or prize expiry has passed.", "领奖期限或奖品有效期已结束。"},
	"noContent":          {"The private prize details are no longer available.", "奖品内容已超过保留期限。"},
	"prizeConfig":        {"Configure a persistent data encryption key before storing private prize data.", "请先配置持久化数据加密密钥，再保存私有奖品数据。"},
}

func Message(key string, zh bool) string {
	entry, exists := messages[key]
	if !exists {
		entry = messages["internal"]
	}
	if zh {
		return entry[1]
	}
	return entry[0]
}
