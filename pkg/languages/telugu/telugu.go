package telugu

import (
	"github.com/Skandesh/go-tamil-clone/pkg/transliterate"
)

// Telugu implements the Language interface for Telugu
type Telugu struct {
	*transliterate.BaseLanguage
}

// NewTelugu creates a new Telugu language instance
func NewTelugu() *Telugu {
	mapping := getTeluguMapping()
	base := transliterate.NewBaseLanguage("Telugu", "telugu", mapping)
	return &Telugu{BaseLanguage: base}
}

// getTeluguMapping returns the transliteration mapping for Telugu
func getTeluguMapping() map[string]string {
	return map[string]string{
		// Vowels
		"a":   "అ",
		"aa":  "ఆ",
		"i":   "ఇ",
		"ii":  "ఈ",
		"u":   "ఉ",
		"uu":  "ఊ",
		"e":   "ఎ",
		"ee":  "ఏ",
		"ai":  "ఐ",
		"o":   "ఒ",
		"oo":  "ఓ",
		"au":  "ఔ",

		// Consonants
		"ka":   "క",
		"kha":  "ఖ",
		"ga":   "గ",
		"gha":  "ఘ",
		"nga":  "ఙ",
		"cha":  "చ",
		"chha": "ఛ",
		"ja":   "జ",
		"jha":  "ఝ",
		"nya":  "ఞ",
		"ta":   "ట",
		"tha":  "ఠ",
		"da":   "డ",
		"dha":  "ఢ",
		"na":   "ణ",
		"tha":  "త",
		"thha": "థ",
		"da":   "ద",
		"dha":  "ధ",
		"na":   "న",
		"pa":   "ప",
		"pha":  "ఫ",
		"ba":   "బ",
		"bha":  "భ",
		"ma":   "మ",
		"ya":   "య",
		"ra":   "ర",
		"la":   "ల",
		"va":   "వ",
		"sha":  "శ",
		"shha": "ష",
		"sa":   "స",
		"ha":   "హ",
		"lha":  "ళ",

		// Common combinations
		"kaa":  "కా",
		"ki":   "కి",
		"kii":  "కీ",
		"ku":   "కు",
		"kuu":  "కూ",
		"ke":   "కె",
		"kee":  "కే",
		"kai":  "కై",
		"ko":   "కొ",
		"koo":  "కో",

		"maa":  "మా",
		"mi":   "మి",
		"mii":  "మీ",
		"mu":   "ము",
		"muu":  "మూ",
		"me":   "మె",
		"mee":  "మే",

		"naa":  "నా",
		"ni":   "ని",
		"nii":  "నీ",
		"nu":   "ను",
		"nuu":  "నూ",
		"ne":   "నె",
		"nee":  "నే",

		"raa":  "రా",
		"ri":   "రి",
		"rii":  "రీ",
		"ru":   "రు",
		"ruu":  "రూ",
		"re":   "రె",
		"ree":  "రే",

		// Common words
		"namaskaram": "నమస్కారం",
		"dhanyavaadamulu": "ధన్యవాదములు",
		"ela":        "ఎలా",
		"unnaru":     "ఉన్నారు",
		"manchidi":   "మంచిది",
		"nenu":       "నేను",
		"neenu":      "నీవు",
		"miru":       "మీరు",
		"idi":        "ఇది",
		"adi":        "అది",

		// Numbers
		"okati":   "ఒకటి",
		"rendu":   "రెండు",
		"moodu":   "మూడు",
		"naalugu": "నాలుగు",
		"aidu":    "ఐదు",
	}
}
