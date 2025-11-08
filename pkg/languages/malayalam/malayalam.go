package malayalam

import (
	"github.com/Skandesh/go-tamil-clone/pkg/transliterate"
)

// Malayalam implements the Language interface for Malayalam
type Malayalam struct {
	*transliterate.BaseLanguage
}

// NewMalayalam creates a new Malayalam language instance
func NewMalayalam() *Malayalam {
	mapping := getMalayalamMapping()
	base := transliterate.NewBaseLanguage("Malayalam", "malayalam", mapping)
	return &Malayalam{BaseLanguage: base}
}

// getMalayalamMapping returns the transliteration mapping for Malayalam
func getMalayalamMapping() map[string]string {
	return map[string]string{
		// Vowels
		"a":   "അ",
		"aa":  "ആ",
		"i":   "ഇ",
		"ii":  "ഈ",
		"u":   "ഉ",
		"uu":  "ഊ",
		"e":   "എ",
		"ee":  "ഏ",
		"ai":  "ഐ",
		"o":   "ഒ",
		"oo":  "ഓ",
		"au":  "ഔ",

		// Consonants
		"ka":   "ക",
		"kha":  "ഖ",
		"ga":   "ഗ",
		"gha":  "ഘ",
		"nga":  "ങ",
		"cha":  "ച",
		"chha": "ഛ",
		"ja":   "ജ",
		"jha":  "ഝ",
		"nya":  "ഞ",
		"ta":   "ട",
		"tha":  "ഠ",
		"da":   "ഡ",
		"dha":  "ഢ",
		"na":   "ണ",
		"tha":  "ത",
		"thha": "ഥ",
		"da":   "ദ",
		"dha":  "ധ",
		"na":   "ന",
		"pa":   "പ",
		"pha":  "ഫ",
		"ba":   "ബ",
		"bha":  "ഭ",
		"ma":   "മ",
		"ya":   "യ",
		"ra":   "ര",
		"la":   "ല",
		"va":   "വ",
		"sha":  "ശ",
		"shha": "ഷ",
		"sa":   "സ",
		"ha":   "ഹ",
		"lha":  "ള",
		"zha":  "ഴ",
		"rha":  "റ",

		// Common combinations
		"kaa":  "കാ",
		"ki":   "കി",
		"kii":  "കീ",
		"ku":   "കു",
		"kuu":  "കൂ",
		"ke":   "കെ",
		"kee":  "കേ",

		"naa":  "നാ",
		"ni":   "നി",
		"nii":  "നീ",
		"nu":   "നു",
		"nuu":  "നൂ",
		"ne":   "നെ",
		"nee":  "നേ",

		"maa":  "മാ",
		"mi":   "മി",
		"mii":  "മീ",
		"mu":   "മു",
		"muu":  "മൂ",
		"me":   "മെ",
		"mee":  "മേ",

		// Common words
		"namaskaram": "നമസ്കാരം",
		"nanni":      "നന്ദി",
		"engane":     "എങ്ങനെ",
		"njan":       "ഞാൻ",
		"nee":        "നീ",
		"ningal":     "നിങ്ങൾ",
		"ithu":       "ഇത്",
		"athu":       "അത്",
		"nallathu":   "നല്ലത്",

		// Numbers
		"onnu":   "ഒന്ന്",
		"randu":  "രണ്ട്",
		"moonu":  "മൂന്ന്",
		"naalu":  "നാല്",
		"anchu":  "അഞ്ച്",
	}
}
