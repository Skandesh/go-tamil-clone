package hindi

import (
	"github.com/Skandesh/go-tamil-clone/pkg/transliterate"
)

// Hindi implements the Language interface for Hindi
type Hindi struct {
	*transliterate.BaseLanguage
}

// NewHindi creates a new Hindi language instance
func NewHindi() *Hindi {
	mapping := getHindiMapping()
	base := transliterate.NewBaseLanguage("Hindi", "hindi", mapping)
	return &Hindi{BaseLanguage: base}
}

// getHindiMapping returns the transliteration mapping for Hindi
func getHindiMapping() map[string]string {
	return map[string]string{
		// Vowels
		"a":   "अ",
		"aa":  "आ",
		"i":   "इ",
		"ii":  "ई",
		"u":   "उ",
		"uu":  "ऊ",
		"e":   "ए",
		"ai":  "ऐ",
		"o":   "ओ",
		"au":  "औ",
		"ri":  "ऋ",

		// Consonants with 'a'
		"ka":   "क",
		"kha":  "ख",
		"ga":   "ग",
		"gha":  "घ",
		"nga":  "ङ",
		"cha":  "च",
		"chha": "छ",
		"ja":   "ज",
		"jha":  "झ",
		"nya":  "ञ",
		"ta":   "ट",
		"tha":  "ठ",
		"da":   "ड",
		"dha":  "ढ",
		"na":   "ण",
		"tha":  "त",
		"thha": "थ",
		"da":   "द",
		"dha":  "ध",
		"na":   "न",
		"pa":   "प",
		"pha":  "फ",
		"ba":   "ब",
		"bha":  "भ",
		"ma":   "म",
		"ya":   "य",
		"ra":   "र",
		"la":   "ल",
		"va":   "व",
		"sha":  "श",
		"shha": "ष",
		"sa":   "स",
		"ha":   "ह",

		// Common combinations
		"kaa":  "का",
		"ki":   "कि",
		"kii":  "की",
		"ku":   "कु",
		"kuu":  "कू",
		"ke":   "के",
		"kai":  "कै",
		"ko":   "को",
		"kau":  "कौ",

		"khaa": "खा",
		"khi":  "खि",
		"khii": "खी",
		"khu":  "खु",
		"khuu": "खू",

		"gaa":  "गा",
		"gi":   "गि",
		"gii":  "गी",
		"gu":   "गु",
		"guu":  "गू",
		"ge":   "गे",
		"gai":  "गै",
		"go":   "गो",

		"chaa": "चा",
		"chi":  "चि",
		"chii": "ची",
		"chu":  "चु",
		"chuu": "चू",
		"che":  "चे",
		"cho":  "चो",

		"jaa":  "जा",
		"ji":   "जि",
		"jii":  "जी",
		"ju":   "जु",
		"juu":  "जू",

		"taa":  "टा",
		"ti":   "टि",
		"tii":  "टी",
		"tu":   "टु",
		"tuu":  "टू",

		"thaa": "था",
		"thi":  "थि",
		"thii": "थी",
		"thu":  "थु",
		"thuu": "थू",
		"the":  "थे",

		"daa":  "दा",
		"di":   "दि",
		"dii":  "दी",
		"du":   "दु",
		"duu":  "दू",
		"de":   "दे",
		"do":   "दो",

		"naa":  "ना",
		"ni":   "नि",
		"nii":  "नी",
		"nu":   "नु",
		"nuu":  "नू",
		"ne":   "ने",
		"no":   "नो",

		"paa":  "पा",
		"pi":   "पि",
		"pii":  "पी",
		"pu":   "पु",
		"puu":  "पू",

		"baa":  "बा",
		"bi":   "बि",
		"bii":  "बी",
		"bu":   "बु",
		"buu":  "बू",

		"maa":  "मा",
		"mi":   "मि",
		"mii":  "मी",
		"mu":   "मु",
		"muu":  "मू",
		"me":   "मे",
		"mai":  "मै",

		"yaa":  "या",
		"yi":   "यि",
		"yii":  "यी",
		"yu":   "यु",
		"yuu":  "यू",
		"ye":   "ये",

		"raa":  "रा",
		"ri":   "रि",
		"rii":  "री",
		"ru":   "रु",
		"ruu":  "रू",
		"re":   "रे",

		"laa":  "ला",
		"li":   "लि",
		"lii":  "ली",
		"lu":   "लु",
		"luu":  "लू",
		"le":   "ले",

		"vaa":  "वा",
		"vi":   "वि",
		"vii":  "वी",
		"vu":   "वु",
		"vuu":  "वू",

		"shaa": "शा",
		"shi":  "शि",
		"shii": "शी",
		"shu":  "शु",
		"shuu": "शू",

		"saa":  "सा",
		"si":   "सि",
		"sii":  "सी",
		"su":   "सु",
		"suu":  "सू",
		"se":   "से",

		"haa":  "हा",
		"hi":   "हि",
		"hii":  "ही",
		"hu":   "हु",
		"huu":  "हू",
		"he":   "हे",
		"hai":  "है",
		"ho":   "हो",

		// Common words
		"namaste":  "नमस्ते",
		"dhanyavaad": "धन्यवाद",
		"shukriya": "शुक्रिया",
		"haan":     "हाँ",
		"nahi":     "नहीं",
		"kaise":    "कैसे",
		"kya":      "क्या",
		"main":     "मैं",
		"tum":      "तुम",
		"aap":      "आप",
		"yeh":      "यह",
		"vah":      "वह",
		"acha":     "अच्छा",
		"theek":    "ठीक",
		"bahut":    "बहुत",

		// Numbers
		"ek":     "एक",
		"do":     "दो",
		"teen":   "तीन",
		"char":   "चार",
		"paanch": "पाँच",
	}
}
