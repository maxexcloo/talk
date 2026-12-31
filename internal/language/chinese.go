package language

import (
	"time"
	"unicode"

	"github.com/maxexcloo/talk/internal/numbers"
)

var chinese = Language{
	Code: "zh", Name: "中文", English: "Chinese", Dialect: "Cantonese", Letter: 185 * time.Millisecond,
	Trial: "是的，很高兴认识你。",
	Labels: Labels{
		Start: "开始", Continue: "继续", Hold: "按住说话", Opening: "请稍等", Release: "松开后翻译", Listening: "正在听", Waiting: "正在翻译",
		Replay: "重播", Stop: "停止", End: "结束",
		Settings: "设置", Layout: "布局", Halves: "上下两半", Flip: "翻转", Phones: "两部手机", Manual: "按住", Auto: "自动", Swap: "是另一个人说的", Own: "用我的声音", Talk: "请直接说话", Languages: "语言", ShowSpeed: "显示速度", Done: "完成",
		ShowBig: "放大显示", Saved: "常用语", Edit: "编辑", Add: "添加常用语", Delete: "删除", Example: "示例", Photo: "拍照翻译",
		Examples: []string{"我对花生过敏。这个里面有花生吗？", "请送我到机场。"},
		Usual:    []string{"请说慢一点。", "这个多少钱？"},
		Names:    "名字", AddName: "添加名字",
		Loading:   Loading{Recognition: "正在加载语音识别", Translation: "正在加载翻译", Speech: "正在加载语音", Waiting: "正在等待其他模型完成", Left: "大约还需 {s} 秒"},
		Speed:     Speed{Title: "速度", Total: "总计", Heard: "识别", Translated: "翻译", Spoken: "语音", Connection: "连接", Microphone: "麦克风", Typical: "通常", Slowest: "最慢", Phrases: "句数"},
		Intro:     "把手机平放在两人中间，说话时按住自己这一侧。",
		IntroAuto: "把手机平放在两人中间，直接说话就行。",
		IntroHost: "两人各用自己的手机。",
		IntroJoin: "请说中文，对方的话也会用中文播放。",
		Scan:      "用另一部手机扫描。",
		Registers: map[string]string{"polite": "礼貌", "casual": "随意"},
		Notes: map[string]string{
			"away":         "对方的手机已断开，正在等待重新连接。",
			"blank":        "没有找到文字，请靠近一点再拍。",
			"busy":         "现在使用的人较多，请过几分钟再试。",
			"denied":       "请在浏览器设置中允许使用麦克风，然后点“开始”。",
			"ended":        "因为一段时间没有人说话，对话已结束。",
			"failed":       "没有成功，请再说一遍。",
			"gone":         "这个链接已失效，请索取新的链接。",
			"loading":      "正在准备",
			"microphone":   "无法使用麦克风。请关闭其他正在使用它的应用，然后点“开始”。",
			"numbers":      "请一起核对数字",
			"offline":      "没有网络连接，请再说一遍。",
			"own":          "您说上几秒钟后，译文会开始模仿您的声音。模仿的声音在对话结束后立即删除。",
			"paused":       "点“继续”接着聊。",
			"photo":        "没有成功，请重新拍照。",
			"reconnecting": "正在重新连接",
			"short":        "说话时请一直按住。",
			"silent":       "没有听到声音。请按住自己这一侧，大声一点说。",
			"unready":      "麦克风还没准备好。请按住，等按钮变成橙色后再说话。",
			"words":        "译文可能不太准确",
		},
	},
	Source: "Chinese often drops the subject: supply the most likely one from context.",
	Target: "Write in Simplified Chinese, in everyday spoken Mandarin. Name a currency in full, such as 美元 or 韩元, never 块 alone.",
	Script: unicode.Han,
	Digits: numbers.Chinese.Digits, Numbers: numbers.Chinese.Numbers, Speech: numbers.Chinese.Speech,
}
