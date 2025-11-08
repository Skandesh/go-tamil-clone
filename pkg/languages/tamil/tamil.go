package tamil

import (
	"github.com/Skandesh/go-tamil-clone/pkg/transliterate"
)

// Tamil implements the Language interface for Tamil
type Tamil struct {
	*transliterate.BaseLanguage
}

// NewTamil creates a new Tamil language instance
func NewTamil() *Tamil {
	mapping := getTamilMapping()
	base := transliterate.NewBaseLanguage("Tamil", "tamil", mapping)
	return &Tamil{BaseLanguage: base}
}

// getTamilMapping returns the transliteration mapping for Tamil
func getTamilMapping() map[string]string {
	return map[string]string{
		// Vowels
		"a":   "அ",
		"aa":  "ஆ",
		"i":   "இ",
		"ii":  "ஈ",
		"u":   "உ",
		"uu":  "ஊ",
		"e":   "எ",
		"ee":  "ஏ",
		"ai":  "ஐ",
		"o":   "ஒ",
		"oo":  "ஓ",
		"au":  "ஔ",

		// Consonants
		"ka":  "க",
		"nga": "ங",
		"cha": "ச",
		"ja":  "ஜ",
		"nya": "ஞ",
		"ta":  "ட",
		"nna": "ண",
		"tha": "த",
		"na":  "ன",
		"pa":  "ப",
		"ma":  "ம",
		"ya":  "ய",
		"ra":  "ர",
		"la":  "ல",
		"va":  "வ",
		"zha": "ழ",
		"lha": "ள",
		"ra":  "ற",
		"na":  "ன",
		"sa":  "ஸ",
		"sha": "ஷ",
		"ha":  "ஹ",

		// Common combinations
		"kaa":   "கா",
		"ki":    "கி",
		"kii":   "கீ",
		"ku":    "கு",
		"kuu":   "கூ",
		"ke":    "கெ",
		"kee":   "கே",
		"kai":   "கை",
		"ko":    "கொ",
		"koo":   "கோ",
		"kau":   "கௌ",

		"nga":   "ங",
		"ngaa":  "ஙா",
		"ngi":   "ஙி",
		"ngii":  "ஙீ",
		"ngu":   "ஙு",
		"nguu":  "ஙூ",

		"cha":   "ச",
		"chaa":  "சா",
		"chi":   "சி",
		"chii":  "சீ",
		"chu":   "சு",
		"chuu":  "சூ",
		"che":   "செ",
		"chee":  "சே",
		"chai":  "சை",
		"cho":   "சொ",
		"choo":  "சோ",

		"nya":   "ஞ",
		"nyaa":  "ஞா",
		"nyi":   "ஞி",

		"ta":    "ட",
		"taa":   "டா",
		"ti":    "டி",
		"tii":   "டீ",
		"tu":    "டு",
		"tuu":   "டூ",

		"nna":   "ண",
		"nnaa":  "ணா",
		"nni":   "ணி",
		"nnii":  "ணீ",

		"tha":   "த",
		"thaa":  "தா",
		"thi":   "தி",
		"thii":  "தீ",
		"thu":   "து",
		"thuu":  "தூ",
		"the":   "தெ",
		"thee":  "தே",
		"thai":  "தை",

		"na":    "ன",
		"naa":   "னா",
		"ni":    "னி",
		"nii":   "னீ",
		"nu":    "னு",
		"nuu":   "னூ",
		"ne":    "னெ",
		"nee":   "னே",

		"pa":    "ப",
		"paa":   "பா",
		"pi":    "பி",
		"pii":   "பீ",
		"pu":    "பு",
		"puu":   "பூ",

		"ma":    "ம",
		"maa":   "மா",
		"mi":    "மி",
		"mii":   "மீ",
		"mu":    "மு",
		"muu":   "மூ",
		"me":    "மெ",
		"mee":   "மே",

		"ya":    "ய",
		"yaa":   "யா",
		"yi":    "யி",

		"ra":    "ர",
		"raa":   "ரா",
		"ri":    "ரி",
		"rii":   "ரீ",
		"ru":    "ரு",
		"ruu":   "ரூ",

		"la":    "ல",
		"laa":   "லா",
		"li":    "லி",
		"lii":   "லீ",
		"lu":    "லு",
		"luu":   "லூ",

		"va":    "வ",
		"vaa":   "வா",
		"vi":    "வி",
		"vii":   "வீ",
		"vu":    "வு",
		"vuu":   "வூ",

		"zha":   "ழ",
		"zhaa":  "ழா",
		"zhi":   "ழி",

		"lha":   "ள",
		"lhaa":  "ளா",
		"lhi":   "ளி",

		// Common words
		"vanakkam":  "வணக்கம்",
		"nandri":    "நன்றி",
		"eppadi":    "எப்படி",
		"nalla":     "நல்ல",
		"naan":      "நான்",
		"nee":       "நீ",
		"avan":      "அவன்",
		"aval":      "அவள்",
		"ithu":      "இது",
		"athu":      "அது",

		// Numbers
		"onnu":   "ஒன்று",
		"rendu":  "ரெண்டு",
		"moonu":  "மூன்று",
		"naalu":  "நான்கு",
		"ainthu": "ஐந்து",
	}
}
