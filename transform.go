package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Entry point — runs all transformations in order
func Transform(text string) string {
	words := strings.Fields(text)
	words = applyCommands(words)
	result := strings.Join(words, " ")
	result = fixPunctuation(result)
	result = fixQuotes(result)
	result = fixAtoAn(result)
	return result
}

// Handles (hex), (bin), (up), (low), (cap) and their ,N variants
func applyCommands(words []string) []string {
	out := []string{}
	i := 0
	for i < len(words) {
		w := words[i]

		// Handle (up), (low), (cap) — with optional number
		if cmd, n, ok := parseCmd(w); ok {
			count := 1
			if n > 0 {
				count = n
			}
			for j := len(out) - count; j < len(out); j++ {
				if j >= 0 {
					out[j] = applyCase(out[j], cmd)
				}
			}
			i++
			continue
		}

		// Handle (hex) and (bin) — look at the NEXT word
		if i+1 < len(words) {
			next := words[i+1]
			if next == "(hex)" {
				if val, err := strconv.ParseInt(w, 16, 64); err == nil {
					out = append(out, fmt.Sprintf("%d", val))
					i += 2
					continue
				}
			}
			if next == "(bin)" {
				if val, err := strconv.ParseInt(w, 2, 64); err == nil {
					out = append(out, fmt.Sprintf("%d", val))
					i += 2
					continue
				}
			}
		}

		out = append(out, w)
		i++
	}
	return out
}

// Parses (up), (low), (cap), (up, 3), (cap, 6) etc.
func parseCmd(s string) (cmd string, n int, ok bool) {
	re := regexp.MustCompile(`^\((up|low|cap)(?:,\s*(\d+))?\)$`)
	m := re.FindStringSubmatch(s)
	if m == nil {
		return "", 0, false
	}
	cmd = m[1]
	if m[2] != "" {
		n, _ = strconv.Atoi(m[2])
	}
	return cmd, n, true
}

// Applies up/low/cap to a single word
func applyCase(word, cmd string) string {
	switch cmd {
	case "up":
		return strings.ToUpper(word)
	case "low":
		return strings.ToLower(word)
	case "cap":
		if len(word) == 0 {
			return word
		}
		r := []rune(word)
		return string(unicode.ToUpper(r[0])) + strings.ToLower(string(r[1:]))
	}
	return word
}

// Fixes spacing around . , ! ? : ;
func fixPunctuation(text string) string {
	// Remove space(s) BEFORE punctuation
	re1 := regexp.MustCompile(` +([.,!?:;]+)`)
	text = re1.ReplaceAllString(text, "$1")

	// Ensure ONE space AFTER punctuation (when followed by a letter/digit)
	re2 := regexp.MustCompile(`([.,!?:;]+)([^\s.,!?:;'"])`)
	text = re2.ReplaceAllString(text, "$1 $2")

	return strings.TrimSpace(text)
}

// Fixes ' word ' -> 'word' and ' many words ' -> 'many words'
func fixQuotes(text string) string {
	re := regexp.MustCompile(`'\s+(.+?)\s+'`)
	return re.ReplaceAllString(text, "'$1'")
}

// Turns 'a' into 'an' before words starting with a vowel or h
func fixAtoAn(text string) string {
	words := strings.Fields(text)
	for i := 0; i < len(words)-1; i++ {
		w := words[i]
		next := words[i+1]
		if (w == "a" || w == "A") && len(next) > 0 {
			first := unicode.ToLower([]rune(next)[0])
			if strings.ContainsRune("aeiouAEIOUhH", first) {
				if w == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}
	return strings.Join(words, " ")
}
