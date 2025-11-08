package marathi

import (
	"github.com/Skandesh/go-tamil-clone/pkg/transliterate"
)

// Marathi implements the Language interface for Marathi
type Marathi struct {
	*transliterate.BaseLanguage
}

// NewMarathi creates a new Marathi language instance
func NewMarathi() *Marathi {
	mapping := getMarathiMapping()
	base := transliterate.NewBaseLanguage("Marathi", "marathi", mapping)
	return &Marathi{BaseLanguage: base}
}

// getMarathiMapping returns the transliteration mapping for Marathi
func getMarathiMapping() map[string]string {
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

		// Consonants (same as Hindi/Devanagari script)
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
		"lha":  "ळ",

		// Common combinations
		"kaa":  "का",
		"ki":   "कि",
		"kii":  "की",
		"ku":   "कु",
		"kuu":  "कू",
		"ke":   "के",
		"kai":  "कै",
		"ko":   "को",

		"naa":  "ना",
		"ni":   "नि",
		"nii":  "नी",
		"nu":   "नु",
		"nuu":  "नू",
		"ne":   "ने",
		"no":   "नो",

		"maa":  "मा",
		"mi":   "मि",
		"mii":  "मी",
		"mu":   "मु",
		"muu":  "मू",
		"me":   "मे",
		"mai":  "मै",

		// Common words
		"namaskar": "नमस्कार",
		"dhanyavaad": "धन्यवाद",
		"kasa":     "कसा",
		"kay":      "काय",
		"hoy":      "होय",
		"nahi":     "नाही",
		"mi":       "मी",
		"tu":       "तू",
		"tumhi":    "तुम्ही",
		"he":       "हे",
		"te":       "ते",
		"chaan":    "चांगले",

		// Numbers
		"ek":    "एक",
		"don":   "दोन",
		"teen":  "तीन",
		"char":  "चार",
		"paach": "पाच",
	}
}
