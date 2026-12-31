package numbers

import (
	"strconv"
	"strings"
	"testing"
)

var spellings = map[string]*Spelling{"de": German, "fr": French, "es": Spanish, "zh": Chinese, "ja": Japanese}

func TestSpellingsReadWhatTheySay(t *testing.T) {
	for code, s := range spellings {
		for _, step := range []struct{ to, by int64 }{{12000, 1}, {3_000_000, 977}, {2_000_000_000, 7_654_321}} {
			for n := int64(13); n < step.to; n += step.by {
				said := s.say(n)
				numbers := s.Numbers(said)
				if len(numbers) != 1 || numbers[0].Value != strconv.FormatInt(n, 10) {
					t.Fatalf("%s: %d is said %q and read %v", code, n, said, numbers)
				}
			}
		}
	}
}

func TestSpellingsDigits(t *testing.T) {
	for _, test := range []struct{ code, said, want string }{
		{"de", "Das kostet siebenundvierzigtausendfünfhundert Won.", "Das kostet 47.500 Won."},
		{"de", "Ich bin neunzehnhundertachtundachtzig geboren.", "Ich bin 1988 geboren."},
		{"de", "Drei Komma fünf Kilo.", "3,5 Kilo."},
		{"de", "Hast du eine Minute? Einen Moment.", "Hast du eine Minute? Einen Moment."},
		{"de", "Das macht fünf Euro.", "Das macht 5 Euro."},
		{"de", "Tausend Euro, tausendfünfhundert Won.", "1000 Euro, 1500 Won."},
		{"de", "Tausend Dank!", "Tausend Dank!"},
		{"de", "Achtung, wir sind allein.", "Achtung, wir sind allein."},
		{"fr", "Ça fait quarante-sept mille cinq cents wons.", "Ça fait 47 500 wons."},
		{"fr", "J'ai quatre-vingt-dix-sept ans.", "J'ai 97 ans."},
		{"de", "Die Miete ist 1250000 Won, etwa 2 1/2 Mal.", "Die Miete ist 1.250.000 Won, etwa 2,5 Mal."},
		{"fr", "C'est zéro un zéro un deux trois quatre.", "C'est 0101234."},
		{"zh", "三块一个。", "3块一个。"},
		{"zh", "一共三块五。", "一共3.5块。"},
		{"fr", "Ce sera trois dollars cinquante.", "Ce sera 3,50 dollars."},
		{"es", "Son 3 dólares con 50.", "Son 3,50 dólares."},
		{"fr", "Vingt et un euros.", "21 euros."},
		{"fr", "Un et deux.", "Un et deux."},
		{"fr", "Il est neuf, ce sac.", "Il est neuf, ce sac."},
		{"es", "Cuesta cuarenta y siete mil quinientos wones.", "Cuesta 47.500 wones."},
		{"es", "Tengo treinta y un años.", "Tengo 31 años."},
		{"es", "Son veintiún euros.", "Son 21 euros."},
		{"es", "Son veintiuna libras.", "Son 21 libras."},
		{"es", "Tengo veintiún años.", "Tengo 21 años."},
		{"es", "Son veintiuno.", "Son 21."},
		{"de", "Das macht einhundertein Euro.", "Das macht 101 Euro."},
		{"de", "Das macht hundertfünf Euro.", "Das macht 105 Euro."},
		{"de", "Das macht hundert Euro, nicht hundertfünfzig.", "Das macht 100 Euro, nicht 150."},
		{"de", "Hundert Leute, Hunderte von Fragen.", "Hundert Leute, Hunderte von Fragen."},
		{"es", "Una mesa para dos.", "Una mesa para dos."},
		{"zh", "一共四万七千五百韩元。", "一共47,500韩元。"},
		{"zh", "四万七", "47,000"},
		{"zh", "二零二六年", "2026年"},
		{"zh", "三点五十分见。", "三点50分见。"},
		{"zh", "十分感谢，等一下。", "十分感谢，等一下。"},
		{"zh", "这个两百块。", "这个200块。"},
		{"ja", "四万七千五百ウォンです。", "47,500ウォンです。"},
		{"ja", "4万7500ウォンです。", "47,500ウォンです。"},
		{"ja", "一緒に行きましょう。", "一緒に行きましょう。"},
		{"ja", "三時に会いましょう。", "三時に会いましょう。"},
	} {
		if got := spellings[test.code].Digits(test.said); got != test.want {
			t.Errorf("%s: %q became %q, not %q", test.code, test.said, got, test.want)
		}
	}
}

func TestSpellingsSpeech(t *testing.T) {
	for _, test := range []struct{ code, text, want string }{
		{"de", "Das kostet 47.500 Won.", "Das kostet siebenundvierzigtausendfünfhundert Won."},
		{"de", "Es kostet 3,50 €.", "Es kostet drei Euro fünfzig."},
		{"de", "Um 15:30 am 3. Mai 1988.", "Um fünfzehn Uhr dreißig am dritten Mai neunzehnhundertachtundachtzig."},
		{"fr", "Ça coûte 47 500 wons.", "Ça coûte quarante-sept mille cinq cents wons."},
		{"fr", "À 15h30, au 2e étage.", "À quinze heures trente, au deuxième étage."},
		{"fr", "La 1ère fois, la 1re rue.", "La première fois, la première rue."},
		{"fr", "Les 1ères places, le 1er étage.", "Les premières places, le premier étage."},
		{"fr", "La 2ème fois, la 21e rue.", "La deuxième fois, la vingt et unième rue."},
		{"fr", "J'ai 1 réservation.", "J'ai 1 réservation."},
		{"fr", "C'est 12,50 €.", "C'est douze euros cinquante."},
		{"es", "Cuesta 47.500 wones.", "Cuesta cuarenta y siete mil quinientos wones."},
		{"fr", "À 15 h 30, à 9 h.", "À quinze heures trente, à neuf heures."},
		{"fr", "Ce sera 3.50 dollars.", "Ce sera trois dollars cinquante."},
		{"de", "Um 9:15 Uhr. 1.250.000 Won.", "Um neun Uhr fünfzehn. eine Million zweihundertfünfzigtausend Won."},
		{"es", "El 20% de 3,5 kg.", "El veinte por ciento de tres coma cinco kilos."},
		{"de", "1 €, $1 und 1,50 €.", "ein Euro, ein Dollar und ein Euro fünfzig."},
		{"de", "101 € oder 101 Euro.", "einhundertein Euro oder einhundertein Euro."},
		{"de", "21 €, 6 € und 1500 Euro.", "einundzwanzig Euro, sechs Euro und fünfzehnhundert Euro."},
		{"de", "Zimmer 101.", "Zimmer einhunderteins."},
		{"es", "1 €, $1, £1, ₩1 y ¥1.", "un euro, un dólar, una libra, un won y un yen."},
		{"es", "1,50 € o 1,50 euros.", "un euro con cincuenta o un euro con cincuenta."},
		{"es", "21 €, 21 euros y 31 dólares.", "veintiún euros, veintiún euros y treinta y un dólares."},
		{"es", "£21", "veintiuna libras"},
		{"es", "21.000 € y 20 €.", "veintiún mil euros y veinte euros."},
		{"es", "Habitación 21.", "Habitación veintiuno."},
		{"zh", "一共47,500韩元。", "一共四万七千五百韩元。"},
		{"zh", "2026年12月28日15:30", "二零二六年十二月二十八日十五点三十分"},
		{"zh", "打8折，20%", "打八折，百分之二十"},
		{"zh", "第2天去第2个路口。", "第二天去第二个路口。"},
		{"zh", "在2楼。", "在二楼。"},
		{"zh", "坐2路公交车。", "坐二路公交车。"},
		{"zh", "2号线，2号出口。", "二号线，二号出口。"},
		{"zh", "2月2日，2年级，2等座。", "二月二日，二年级，二等座。"},
		{"zh", "占2分之1。", "占二分之一。"},
		{"zh", "1、2、3", "一、二、三"},
		{"zh", "等2天，2个月，2年。", "等两天，两个月，两年。"},
		{"zh", "2点见，要2小时。", "两点见，要两小时。"},
		{"zh", "2个人，2张票，2杯水。", "两个人，两张票，两杯水。"},
		{"zh", "一共2元，2万韩元，2美元。", "一共两元，两万韩元，两美元。"},
		{"zh", "2到3天，2到3楼。", "两到三天，二到三楼。"},
		{"zh", "12个，22天。", "十二个，二十二天。"},
		{"zh", "2公里，2公斤，2米。", "两公里，两公斤，两米。"},
		{"zh", "2:30、02:30、2:00。", "两点三十分、两点三十分、两点。"},
		{"zh", "12:30、22:30、1:02。", "十二点三十分、二十二点三十分、一点二分。"},
		{"zh", "2kg，2 km，2m。", "两公斤，两公里，两米。"},
		{"zh", "3kg，12kg，2.5kg，2GB。", "三公斤，十二公斤，二点五公斤，二GB。"},
		{"zh", "2-3天，2~3kg，1-2个月。", "两到三天，两到三公斤，一到两个月。"},
		{"zh", "2-3楼，第2-3天，12-13天，2-3年级。", "二到三楼，第二到三天，十二到十三天，二到三年级。"},
		{"zh", "买2kg苹果，2m高，5kg米。", "买两公斤苹果，两米高，五公斤米。"},
		{"zh", "200g猪肉，5g网络。", "二百克猪肉，五g网络。"},
		{"ja", "2kg入り", "2キロ入り"},
		{"de", "1 % oder 1%.", "ein Prozent oder ein Prozent."},
		{"de", "21 %, 1,1 % und 0,1 %.", "einundzwanzig Prozent, eins Komma eins Prozent und null Komma eins Prozent."},
		{"fr", "£1, £21 et 1,50 £.", "une livre, vingt et une livres et une livre cinquante."},
		{"fr", "1 €, 21 € et £2.", "un euro, vingt et un euros et deux livres."},
		{"fr", "£11, 21 livres et 1 %.", "onze livres, vingt et un livres et un pour cent."},
		{"es", "£200, £501 y 200 libras.", "doscientas libras, quinientas una libras y doscientas libras."},
		{"es", "£200.000 y £200.000.000.", "doscientas mil libras y doscientos millones de libras."},
		{"es", "£100, 200 € y 200 libros.", "cien libras, doscientos euros y doscientos libros."},
		{"es", "1.000.000 €, $2.000.000 y 1.000.000 euros.", "un millón de euros, dos millones de dólares y un millón de euros."},
		{"es", "1.200.000 €, 1.000 € y 1.000.000.", "un millón doscientos mil euros, mil euros y un millón."},
		{"es", "1 % y 21 %.", "uno por ciento y veintiuno por ciento."},
		{"ja", "47,500ウォンです。", "よんまんななせんごひゃくウォンです。"},
		{"ja", "1,250,000ウォン、1988年、9:15", "ひゃくにじゅうごまんウォン、1988年、9時15分"},
		{"ja", "$3.50です。", "3点ゴードルです。"},
	} {
		if got := spellings[test.code].Speech(test.text); got != test.want {
			t.Errorf("%s: %q is spoken %q, not %q", test.code, test.text, got, test.want)
		}
	}
}

func TestSpellingsCompare(t *testing.T) {
	for _, test := range []struct{ code, said, english string }{
		{"de", "Wir treffen uns um halb vier.", "Let's meet at 3:30."},
		{"de", "Es ist Viertel vor drei.", "It is 2:45."},
		{"fr", "Il est trois heures moins le quart.", "It's a quarter to three."},
		{"fr", "Le 5 janvier à 15 heures.", "January 5 at 3 pm."},
		{"es", "Son las tres menos diez.", "It's 2:50."},
		{"es", "A las cinco y media.", "At 5:30."},
		{"zh", "下午三点半见。", "See you at 3:30 pm."},
		{"zh", "差十分三点。", "Ten to three."},
		{"zh", "一点半，等十分钟。", "1:30, wait 10 minutes."},
		{"de", "Es dauert 2,5 Stunden.", "It takes two and a half hours."},
		{"es", "Tarda dos horas y media.", "It takes 2.5 hours."},
		{"zh", "给你打8折。", "I'll take 20% off."},
		{"zh", "给你打八五折。", "I'll take 15% off."},
		{"ja", "5月3日の午後2時です。", "It's May 3 at 2 pm."},
		{"ja", "三万五千円です。", "It's 35,000 yen."},
	} {
		theirs := spellings[test.code].Numbers(spellings[test.code].Digits(test.said))
		if lost, added := Compare(theirs, English(test.english)); len(lost)+len(added) > 0 {
			t.Errorf("%s: %q to %q lost %v and added %v", test.code, test.said, test.english, lost, added)
		}
		if lost, added := Compare(English(test.english), theirs); len(lost)+len(added) > 0 {
			t.Errorf("%s: %q from %q lost %v and added %v", test.code, test.said, test.english, lost, added)
		}
	}
}

func TestSpellingsShiftedTimes(t *testing.T) {
	for _, test := range []struct{ code, said, required string }{
		{"de", "zehn vor drei", ""},
		{"de", "zehn Minuten vor drei", ""},
		{"de", "viertel vor drei", ""},
		{"de", "halb drei", ""},
		{"de", "5 nach halb 3", ""},
		{"de", "20 vor halb 3", ""},
		{"fr", "trois heures moins dix", ""},
		{"fr", "trois heures moins le quart", ""},
		{"es", "las tres menos diez", ""},
		{"es", "las tres menos cuarto", ""},
		{"zh", "差十分三点", ""},
		{"zh", "差五分三点", ""},
		{"zh", "差10分钟3点", ""},
		{"zh", "差5分一点", ""},
		{"zh", "3点差5分", ""},
		{"ja", "3時10分前", ""},
		{"ja", "3時の10分前", ""},
		{"ja", "三時十分前", ""},
		{"fr", "au moins 15 euros", "15"},
		{"fr", "au moins 20 personnes", "20"},
		{"de", "vor 10 Jahren", "10"},
		{"ja", "5日前", "5"},
		{"ja", "3年前", "3"},
		{"ja", "3時10分前後", "10 3"},
		{"es", "al menos 30 personas", "30"},
		{"de", "Um 10 vor 3 kommen 25 Leute.", "25"},
		{"de", "Um halb 3 kommen 25 Leute.", "25"},
		{"fr", "À 3 heures moins 10, pour 25 personnes.", "25"},
		{"es", "A las 3 menos 10, para 25 personas.", "25"},
		{"zh", "差5分3点，25个人。", "25"},
		{"zh", "3点差5分，25个人。", "25"},
		{"ja", "3時10分前に25人です。", "25"},
	} {
		s := spellings[test.code]
		if got := strings.Join(values(s.Numbers(s.Digits(test.said)), true), " "); got != test.required {
			t.Errorf("%s: %q requires %q, not %q", test.code, test.said, got, test.required)
		}
	}
}
