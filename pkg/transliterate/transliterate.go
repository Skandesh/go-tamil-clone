package transliterate

import (
	"fmt"
	"strings"
)

// Language represents a supported language
type Language interface {
	// Name returns the language name
	Name() string
	// Code returns the ISO 639 language code
	Code() string
	// Transliterate converts Roman script to native script
	Transliterate(input string) (string, error)
	// GetMapping returns the transliteration mapping
	GetMapping() map[string]string
}

// Engine is the main transliteration engine
type Engine struct {
	languages map[string]Language
}

// NewEngine creates a new transliteration engine
func NewEngine() *Engine {
	return &Engine{
		languages: make(map[string]Language),
	}
}

// RegisterLanguage registers a new language with the engine
func (e *Engine) RegisterLanguage(lang Language) {
	e.languages[strings.ToLower(lang.Code())] = lang
}

// Convert transliterates text from Roman script to the specified language script
func (e *Engine) Convert(text, languageCode string) (string, error) {
	lang, exists := e.languages[strings.ToLower(languageCode)]
	if !exists {
		return "", fmt.Errorf("language '%s' not supported", languageCode)
	}

	return lang.Transliterate(text)
}

// GetSupportedLanguages returns a list of all supported languages
func (e *Engine) GetSupportedLanguages() []string {
	langs := make([]string, 0, len(e.languages))
	for code, lang := range e.languages {
		langs = append(langs, fmt.Sprintf("%s (%s)", lang.Name(), code))
	}
	return langs
}

// IsLanguageSupported checks if a language is supported
func (e *Engine) IsLanguageSupported(languageCode string) bool {
	_, exists := e.languages[strings.ToLower(languageCode)]
	return exists
}

// GetLanguage returns the language implementation for the given code
func (e *Engine) GetLanguage(languageCode string) (Language, error) {
	lang, exists := e.languages[strings.ToLower(languageCode)]
	if !exists {
		return nil, fmt.Errorf("language '%s' not supported", languageCode)
	}
	return lang, nil
}

// BaseLanguage provides common functionality for language implementations
type BaseLanguage struct {
	name    string
	code    string
	mapping map[string]string
}

// NewBaseLanguage creates a new base language
func NewBaseLanguage(name, code string, mapping map[string]string) *BaseLanguage {
	return &BaseLanguage{
		name:    name,
		code:    code,
		mapping: mapping,
	}
}

// Name returns the language name
func (b *BaseLanguage) Name() string {
	return b.name
}

// Code returns the language code
func (b *BaseLanguage) Code() string {
	return b.code
}

// GetMapping returns the transliteration mapping
func (b *BaseLanguage) GetMapping() map[string]string {
	return b.mapping
}

// Transliterate performs basic transliteration using the mapping
func (b *BaseLanguage) Transliterate(input string) (string, error) {
	input = strings.ToLower(input)
	result := strings.Builder{}

	i := 0
	for i < len(input) {
		matched := false

		// Try to match longest substring first (up to 4 characters)
		for length := 4; length >= 1; length-- {
			if i+length > len(input) {
				continue
			}

			substr := input[i : i+length]
			if char, exists := b.mapping[substr]; exists {
				result.WriteString(char)
				i += length
				matched = true
				break
			}
		}

		// If no match found, keep the original character
		if !matched {
			result.WriteByte(input[i])
			i++
		}
	}

	return result.String(), nil
}
