package language

import (
	"regexp"
	"time"
	"unicode"

	"github.com/maxexcloo/talk/internal/numbers"
)

var japanese = Language{
	Code: "ja", Name: "日本語", English: "Japanese", Letter: 130 * time.Millisecond,
	Trial: "はい、お会いできてうれしいです。",
	Registers: []Register{
		{ID: "polite", Prompt: "Use polite です・ます speech, as to a partner's parents and other elders, with respectful forms for what the listener does. Never use あなた where a Japanese speaker would leave it out."},
		{ID: "casual", Prompt: "Use casual plain speech, as between close friends or partners, and never です or ます.", Slip: regexp.MustCompile(`(です|ます|ません|ました|でした|ください)(か|ね|よ|よね)?([。．.?!？！…]|$)`)},
	},
	Labels: Labels{
		Start: "開始", Continue: "続ける", Hold: "押しながら話す", Opening: "お待ちください", Release: "離すと翻訳します", Listening: "聞いています", Waiting: "翻訳中",
		Replay: "もう一度聞く", Stop: "停止", End: "終了",
		Settings: "設定", Layout: "画面の配置", Halves: "上下半分", Flip: "反転", Phones: "スマホ2台", Manual: "長押し", Auto: "自動", Swap: "話したのは相手です", Own: "自分の声を使う", Talk: "そのまま話してください", Languages: "言語", ShowSpeed: "速度を表示", Done: "完了",
		ShowBig: "大きく表示", Saved: "保存したフレーズ", Edit: "編集", Add: "フレーズを追加", Delete: "削除", Example: "例", Photo: "写真を翻訳",
		Examples: []string{"ピーナッツアレルギーがあります。これに入っていますか？", "空港までお願いします。"},
		Usual:    []string{"ゆっくり話してください。", "これはいくらですか？"},
		Names:    "名前", AddName: "名前を追加",
		Loading:   Loading{Recognition: "音声認識を読み込んでいます", Translation: "翻訳を読み込んでいます", Speech: "音声を読み込んでいます", Waiting: "ほかのモデルの終了を待っています", Left: "残り約{s}秒"},
		Speed:     Speed{Title: "速度", Total: "合計", Heard: "認識", Translated: "翻訳", Spoken: "音声", Connection: "接続", Microphone: "マイク", Typical: "標準", Slowest: "最大", Phrases: "文の数"},
		Intro:     "スマホを二人の間に置き、自分の側を押しながら話してください。",
		IntroAuto: "スマホを二人の間に置いて、そのまま話してください。",
		IntroHost: "それぞれ自分のスマホを使います。",
		IntroJoin: "日本語で話してください。相手の言葉も日本語で聞こえます。",
		Scan:      "もう1台のスマホで読み取ってください。",
		Registers: map[string]string{"polite": "丁寧", "casual": "カジュアル"},
		Notes: map[string]string{
			"away":         "相手のスマホの接続が切れました。再接続を待っています。",
			"blank":        "文字が見つかりませんでした。近づいてもう一度撮ってください。",
			"busy":         "ただいま混み合っています。数分後にもう一度お試しください。",
			"denied":       "ブラウザの設定でマイクを許可してから、「開始」を押してください。",
			"ended":        "しばらく会話がなかったため終了しました。",
			"failed":       "うまくいきませんでした。もう一度話してください。",
			"gone":         "このリンクは終了しました。新しいリンクをもらってください。",
			"loading":      "準備しています",
			"microphone":   "マイクを使えません。マイクを使っている他のアプリを閉じて、「開始」を押してください。",
			"numbers":      "数字を一緒に確認してください",
			"offline":      "接続がありません。もう一度話してください。",
			"own":          "数秒ほど話すと、その声をまねて翻訳を読み上げます。まねた声は会話が終わると削除されます。",
			"paused":       "「続ける」を押すと再開します。",
			"photo":        "うまくいきませんでした。もう一度撮ってください。",
			"reconnecting": "再接続中",
			"short":        "話している間は押し続けてください。",
			"silent":       "声が聞こえませんでした。自分の側を押して、はっきり話してください。",
			"unready":      "マイクの準備ができていませんでした。ボタンがオレンジ色になるまで押し続けてから話してください。",
			"words":        "翻訳が正確でない可能性があります",
		},
	},
	Source: "Japanese often drops the subject: supply the most likely one from context.",
	Target: "Drop subjects where a Japanese speaker would. Write names from other languages in katakana or kanji.",
	Script: &unicode.RangeTable{R16: []unicode.Range16{{Lo: 0x3005, Hi: 0x3007, Stride: 1}, {Lo: 0x3041, Hi: 0x30ff, Stride: 1}, {Lo: 0x3400, Hi: 0x4dbf, Stride: 1}, {Lo: 0x4e00, Hi: 0x9fff, Stride: 1}}},
	Digits: numbers.Japanese.Digits, Numbers: numbers.Japanese.Numbers, Speech: numbers.Japanese.Speech,
}
