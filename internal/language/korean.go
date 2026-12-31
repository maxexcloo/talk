package language

import (
	"regexp"
	"time"
	"unicode"

	"github.com/maxexcloo/talk/internal/numbers"
)

var korean = Language{
	Code: "ko", Name: "한국어", English: "Korean", Letter: 170 * time.Millisecond,
	Trial: "네, 만나서 반갑습니다.",
	Registers: []Register{
		{ID: "polite", Prompt: "Use polite 존댓말, as to a partner's parents and other elders: warm 해요체 endings (합쇼체 where a Korean would), 저 for the speaker, and honorific forms such as 드시다, 계시다, 주무시다 and -시- for what the listener does. Never use 당신, 너 or a bare 반말 ending."},
		{ID: "casual", Prompt: "Use casual 반말, as between close friends or partners: 해체 endings, 나 and 너, and never 요 or 습니다.", Slip: regexp.MustCompile(`(요|니다|니까|시오)([.?!…~]|$)`)},
	},
	Labels: Labels{
		Start: "시작", Continue: "계속하기", Hold: "누르고 말하세요", Opening: "잠시만요", Release: "손을 떼면 번역돼요", Listening: "듣는 중이에요", Waiting: "번역 중이에요",
		Replay: "다시 듣기", Stop: "멈추기", End: "끝내기",
		Settings: "설정", Layout: "화면 배치", Halves: "반반", Flip: "뒤집기", Phones: "휴대폰 두 대", Manual: "누르기", Auto: "자동", Swap: "다른 사람이 말했어요", Own: "내 목소리 쓰기", Talk: "편하게 말씀하세요", Languages: "언어", ShowSpeed: "속도 표시", Done: "완료",
		ShowBig: "크게 보기", Saved: "저장한 문장", Edit: "편집", Add: "문장 추가", Delete: "삭제", Example: "예시", Photo: "사진 번역",
		Examples: []string{"저는 땅콩 알레르기가 있어요. 여기에 땅콩이 들어 있나요?", "공항까지 가 주세요."},
		Usual:    []string{"천천히 말씀해 주세요.", "이거 얼마예요?"},
		Names:    "이름", AddName: "이름 추가",
		Loading:   Loading{Recognition: "음성 인식을 불러오는 중이에요", Translation: "번역을 불러오는 중이에요", Speech: "목소리를 불러오는 중이에요", Waiting: "다른 모델이 끝나기를 기다리는 중이에요", Left: "약 {s}초 남았어요"},
		Speed:     Speed{Title: "속도", Total: "전체", Heard: "인식", Translated: "번역", Spoken: "음성", Connection: "연결", Microphone: "마이크", Typical: "보통", Slowest: "최대", Phrases: "문장 수"},
		Intro:     "휴대폰을 두 사람 사이에 놓고, 자기 쪽 화면을 누른 채 말씀하세요.",
		IntroAuto: "휴대폰을 두 사람 사이에 놓고 편하게 말씀하세요.",
		IntroHost: "각자 자기 휴대폰을 사용하세요.",
		IntroJoin: "한국어로 말씀하시면 상대방 말도 한국어로 들려 드려요.",
		Scan:      "다른 휴대폰으로 스캔하세요.",
		Registers: map[string]string{"polite": "존댓말", "casual": "반말"},
		Notes: map[string]string{
			"away":         "상대방 휴대폰의 연결이 끊겼어요. 다시 연결되기를 기다리고 있어요.",
			"blank":        "글자를 찾지 못했어요. 더 가까이에서 다시 찍어 주세요.",
			"busy":         "지금은 사용자가 많아요. 잠시 후 다시 시도해 주세요.",
			"denied":       "브라우저 설정에서 마이크를 허용한 뒤 시작을 눌러 주세요.",
			"ended":        "한동안 말씀이 없어 대화를 끝냈어요.",
			"failed":       "번역하지 못했어요. 다시 말씀해 주세요.",
			"gone":         "이 링크는 끝났어요. 새 링크를 받아 주세요.",
			"loading":      "준비하고 있어요",
			"microphone":   "마이크를 사용할 수 없어요. 다른 앱을 닫고 시작을 눌러 주세요.",
			"numbers":      "숫자를 함께 확인해 주세요",
			"offline":      "연결이 끊겼어요. 다시 말씀해 주세요.",
			"own":          "몇 초 정도 말씀하시면 그 목소리를 따라 번역을 들려 드려요. 따라 한 목소리는 대화가 끝나면 바로 삭제돼요.",
			"paused":       "계속하기를 눌러 주세요.",
			"photo":        "번역하지 못했어요. 사진을 다시 찍어 주세요.",
			"reconnecting": "다시 연결 중",
			"short":        "말씀하시는 동안 계속 눌러 주세요.",
			"silent":       "소리가 들리지 않았어요. 화면을 누르고 말씀해 주세요.",
			"unready":      "마이크가 아직 준비되지 않았어요. 버튼이 주황색으로 바뀔 때까지 누른 다음 말씀해 주세요.",
			"words":        "번역이 정확하지 않을 수 있어요",
		},
	},
	Source: "Korean often drops the subject: supply the most likely one from context.",
	Target: "Drop subjects where a Korean would. Write in Hangul only, with names from the English in Hangul or as given; no Chinese characters.",
	Script: unicode.Hangul,
	Digits: numbers.KoreanDigits, Numbers: numbers.Korean, Speech: numbers.KoreanSpeech,
}
