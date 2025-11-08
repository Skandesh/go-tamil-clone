package bengali

import (
	"github.com/Skandesh/go-tamil-clone/pkg/transliterate"
)

// Bengali implements the Language interface for Bengali
type Bengali struct {
	*transliterate.BaseLanguage
}

// NewBengali creates a new Bengali language instance
func NewBengali() *Bengali {
	mapping := getBengaliMapping()
	base := transliterate.NewBaseLanguage("Bengali", "bengali", mapping)
	return &Bengali{BaseLanguage: base}
}

// getBengaliMapping returns the transliteration mapping for Bengali
func getBengaliMapping() map[string]string {
	return map[string]string{
		// Vowels
		"a":   "অ",
		"aa":  "আ",
		"i":   "ই",
		"ii":  "ঈ",
		"u":   "উ",
		"uu":  "ঊ",
		"e":   "এ",
		"ai":  "ঐ",
		"o":   "ও",
		"au":  "ঔ",

		// Consonants
		"ka":   "ক",
		"kha":  "খ",
		"ga":   "গ",
		"gha":  "ঘ",
		"nga":  "ঙ",
		"cha":  "চ",
		"chha": "ছ",
		"ja":   "জ",
		"jha":  "ঝ",
		"nya":  "ঞ",
		"ta":   "ট",
		"tha":  "ঠ",
		"da":   "ড",
		"dha":  "ঢ",
		"na":   "ণ",
		"tha":  "ত",
		"thha": "থ",
		"da":   "দ",
		"dha":  "ধ",
		"na":   "ন",
		"pa":   "প",
		"pha":  "ফ",
		"ba":   "ব",
		"bha":  "ভ",
		"ma":   "ম",
		"ya":   "য",
		"ra":   "র",
		"la":   "ল",
		"va":   "ব",
		"sha":  "শ",
		"shha": "ষ",
		"sa":   "স",
		"ha":   "হ",

		// Common combinations
		"kaa":  "কা",
		"ki":   "কি",
		"kii":  "কী",
		"ku":   "কু",
		"kuu":  "কূ",
		"ke":   "কে",
		"kai":  "কৈ",
		"ko":   "কো",

		"naa":  "না",
		"ni":   "নি",
		"nii":  "নী",
		"nu":   "নু",
		"nuu":  "নূ",
		"ne":   "নে",
		"no":   "নো",

		"maa":  "মা",
		"mi":   "মি",
		"mii":  "মী",
		"mu":   "মু",
		"muu":  "মূ",
		"me":   "মে",

		"baa":  "বা",
		"bi":   "বি",
		"bii":  "বী",
		"bu":   "বু",
		"buu":  "বূ",

		// Common words
		"nomoshkar": "নমস্কার",
		"dhonnobad": "ধন্যবাদ",
		"kemon":     "কেমন",
		"achen":     "আছেন",
		"bhalo":     "ভালো",
		"ami":       "আমি",
		"tumi":      "তুমি",
		"apni":      "আপনি",
		"eta":       "এটা",
		"ota":       "ওটা",

		// Numbers
		"ek":    "এক",
		"dui":   "দুই",
		"tin":   "তিন",
		"char":  "চার",
		"panch": "পাঁচ",
	}
}
