package kannada

import (
	"github.com/Skandesh/go-tamil-clone/pkg/transliterate"
)

// Kannada implements the Language interface for Kannada
type Kannada struct {
	*transliterate.BaseLanguage
}

// NewKannada creates a new Kannada language instance
func NewKannada() *Kannada {
	mapping := getKannadaMapping()
	base := transliterate.NewBaseLanguage("Kannada", "kannada", mapping)
	return &Kannada{BaseLanguage: base}
}

// getKannadaMapping returns the transliteration mapping for Kannada
func getKannadaMapping() map[string]string {
	return map[string]string{
		// Vowels
		"a":   "ಅ",
		"aa":  "ಆ",
		"i":   "ಇ",
		"ii":  "ಈ",
		"u":   "ಉ",
		"uu":  "ಊ",
		"e":   "ಎ",
		"ee":  "ಏ",
		"ai":  "ಐ",
		"o":   "ಒ",
		"oo":  "ಓ",
		"au":  "ಔ",

		// Consonants
		"ka":   "ಕ",
		"kha":  "ಖ",
		"ga":   "ಗ",
		"gha":  "ಘ",
		"nga":  "ಙ",
		"cha":  "ಚ",
		"chha": "ಛ",
		"ja":   "ಜ",
		"jha":  "ಝ",
		"nya":  "ಞ",
		"ta":   "ಟ",
		"tha":  "ಠ",
		"da":   "ಡ",
		"dha":  "ಢ",
		"na":   "ಣ",
		"tha":  "ತ",
		"thha": "ಥ",
		"da":   "ದ",
		"dha":  "ಧ",
		"na":   "ನ",
		"pa":   "ಪ",
		"pha":  "ಫ",
		"ba":   "ಬ",
		"bha":  "ಭ",
		"ma":   "ಮ",
		"ya":   "ಯ",
		"ra":   "ರ",
		"la":   "ಲ",
		"va":   "ವ",
		"sha":  "ಶ",
		"shha": "ಷ",
		"sa":   "ಸ",
		"ha":   "ಹ",
		"lha":  "ಳ",

		// Common combinations
		"kaa":  "ಕಾ",
		"ki":   "ಕಿ",
		"kii":  "ಕೀ",
		"ku":   "ಕು",
		"kuu":  "ಕೂ",
		"ke":   "ಕೆ",
		"kee":  "ಕೇ",

		"naa":  "ನಾ",
		"ni":   "ನಿ",
		"nii":  "ನೀ",
		"nu":   "ನು",
		"nuu":  "ನೂ",
		"ne":   "ನೆ",
		"nee":  "ನೇ",

		"maa":  "ಮಾ",
		"mi":   "ಮಿ",
		"mii":  "ಮೀ",
		"mu":   "ಮು",
		"muu":  "ಮೂ",

		"raa":  "ರಾ",
		"ri":   "ರಿ",
		"rii":  "ರೀ",
		"ru":   "ರು",
		"ruu":  "ರೂ",

		// Common words
		"namaskara": "ನಮಸ್ಕಾರ",
		"dhanyavaada": "ಧನ್ಯವಾದ",
		"hegiddiri": "ಹೇಗಿದ್ದೀರಿ",
		"chennagide": "ಚೆನ್ನಾಗಿದೆ",
		"naanu":     "ನಾನು",
		"neevu":     "ನೀವು",
		"idhu":      "ಇದು",
		"adhu":      "ಅದು",

		// Numbers
		"ondu":   "ಒಂದು",
		"eradu":  "ಎರಡು",
		"mooru":  "ಮೂರು",
		"naalku": "ನಾಲ್ಕು",
		"aidu":   "ಐದು",
	}
}
