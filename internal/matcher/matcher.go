package matcher

import (
	"math"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/PrashikshitSaini/Deja/internal/model"
)

var simpleWrappers = map[string]bool{
	"builtin":   true,
	"command":   true,
	"exec":      true,
	"nocorrect": true,
	"noglob":    true,
	"time":      true,
}

var sudoOptionsWithValues = map[string]bool{
	"-C": true, "-D": true, "-g": true, "-h": true, "-p": true,
	"-R": true, "-r": true, "-T": true, "-u": true,
	"--chdir": true, "--chroot": true, "--close-from": true,
	"--group": true, "--host": true, "--prompt": true,
	"--role": true, "--type": true, "--user": true,
}

// Words performs best-effort shell tokenization and tolerates partial input.
func Words(input string) []string {
	var words []string
	var current strings.Builder
	var quote rune
	escaped := false
	started := false
	flush := func() {
		if started {
			words = append(words, current.String())
			current.Reset()
			started = false
		}
	}

	for _, character := range input {
		if escaped {
			current.WriteRune(character)
			started = true
			escaped = false
			continue
		}
		if character == '\\' && quote != '\'' {
			started = true
			escaped = true
			continue
		}
		if quote != 0 {
			if character == quote {
				quote = 0
			} else {
				current.WriteRune(character)
				started = true
			}
			continue
		}
		if character == '\'' || character == '"' {
			started = true
			quote = character
			continue
		}
		if unicode.IsSpace(character) {
			flush()
			continue
		}
		if strings.ContainsRune("|&;()", character) {
			flush()
			words = append(words, string(character))
			continue
		}
		current.WriteRune(character)
		started = true
	}
	if escaped {
		current.WriteRune('\\')
	}
	flush()
	return words
}

func assignment(token string) bool {
	equals := strings.IndexByte(token, '=')
	if equals < 1 {
		return false
	}
	for index, character := range token[:equals] {
		if index == 0 && !(character == '_' || unicode.IsLetter(character)) {
			return false
		}
		if index > 0 && !(character == '_' || unicode.IsLetter(character) || unicode.IsDigit(character)) {
			return false
		}
	}
	return true
}

func skipOptions(tokens []string, index int, withValues map[string]bool) int {
	for index < len(tokens) && strings.HasPrefix(tokens[index], "-") {
		option := tokens[index]
		index++
		if withValues[option] && index < len(tokens) {
			index++
		}
	}
	return index
}

// Family returns the executable or shell builtin that owns a command line.
func Family(command string) string {
	tokens := Words(command)
	for index := 0; index < len(tokens); {
		token := tokens[index]
		if assignment(token) {
			index++
			continue
		}

		name := strings.ToLower(filepath.Base(strings.TrimPrefix(token, "\\")))
		if simpleWrappers[name] {
			index++
			index = skipOptions(tokens, index, nil)
			continue
		}
		if name == "env" {
			index++
			index = skipOptions(tokens, index, map[string]bool{
				"-u": true, "--unset": true, "-C": true, "--chdir": true,
				"-S": true, "--split-string": true,
			})
			for index < len(tokens) && assignment(tokens[index]) {
				index++
			}
			continue
		}
		if name == "sudo" {
			index++
			index = skipOptions(tokens, index, sudoOptionsWithValues)
			for index < len(tokens) && assignment(tokens[index]) {
				index++
			}
			continue
		}
		if strings.Contains("|&;()", token) {
			return ""
		}
		return name
	}
	return ""
}

func tokensMatch(query, command string) bool {
	queryText := strings.ToLower(strings.TrimSpace(query))
	if queryText == "" {
		return false
	}
	commandText := strings.ToLower(strings.TrimSpace(command))
	if strings.HasPrefix(commandText, queryText) || strings.Contains(commandText, queryText) {
		return true
	}

	queryWords := Words(queryText)
	commandWords := Words(commandText)
	commandIndex := 0
	for _, queryWord := range queryWords {
		matched := false
		for commandIndex < len(commandWords) {
			candidateWord := commandWords[commandIndex]
			commandIndex++
			if strings.HasPrefix(candidateWord, queryWord) || strings.Contains(candidateWord, queryWord) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return len(queryWords) > 0
}

// matchQuality scores how strongly each typed word matches, in order: 3 when a
// word or its final path component starts with it ("op" → ".../Ops"), 2 when
// an inner part does (".../app-openrouter/..."), and 1 for any other substring.
func matchQuality(query, command string) int {
	commandWords := Words(strings.ToLower(command))
	quality, next := 0, 0
	for _, queryWord := range Words(strings.ToLower(query)) {
		best, bestIndex := 1, -1
		for index := next; index < len(commandWords) && best < 3; index++ {
			word := commandWords[index]
			tier := 0
			if strings.HasPrefix(word, queryWord) ||
				strings.HasPrefix(word[strings.LastIndex(word, "/")+1:], queryWord) {
				tier = 3
			} else {
				for _, part := range strings.FieldsFunc(word, func(r rune) bool { return strings.ContainsRune("/-_.=:", r) }) {
					if strings.HasPrefix(part, queryWord) {
						tier = 2
						break
					}
				}
			}
			if tier > best || (bestIndex < 0 && strings.Contains(word, queryWord)) {
				best, bestIndex = max(best, tier), index
			}
		}
		if bestIndex >= 0 {
			next = bestIndex + 1
		}
		quality += best
	}
	return quality
}

// Rank filters and orders variants using only explainable, local signals.
func Rank(candidates []model.Candidate, query, cwd string, limit int, now float64) []model.Candidate {
	queryText := strings.ToLower(strings.TrimSpace(query))
	requestedFamily := Family(query)
	type rankedCandidate struct {
		model.Candidate
		quality int
		typed   bool
	}
	ranked := make([]rankedCandidate, 0, len(candidates))

	for _, candidate := range candidates {
		displayCommand := candidate.DisplayCommand()
		if !tokensMatch(query, displayCommand) {
			continue
		}
		commandText := strings.ToLower(strings.TrimSpace(displayCommand))
		score := 0.0
		if requestedFamily == candidate.Family {
			score += 60
		} else if strings.HasPrefix(candidate.Family, requestedFamily) {
			score += 25
		}
		if commandText == queryText {
			score += 130
		} else if strings.HasPrefix(commandText, queryText) {
			score += 100
		} else if strings.Contains(commandText, queryText) {
			score += 50
		}
		score += math.Log2(float64(candidate.Uses+1)) * 12
		if cwd != "" && candidate.CWDHits > 0 {
			score += math.Min(35, 15+math.Log2(float64(candidate.CWDHits+1))*5)
		}
		if successRate, ok := candidate.SuccessRate(); ok {
			score += successRate * 10
		}
		if candidate.LastRun > 0 {
			ageDays := math.Max(0, now-candidate.LastRun) / 86_400
			score += 20 / (1 + ageDays/14)
		}
		candidate.Score = score
		ranked = append(ranked, rankedCandidate{
			Candidate: candidate,
			quality:   matchQuality(query, displayCommand),
			typed:     commandText == queryText,
		})
	}

	sort.SliceStable(ranked, func(left, right int) bool {
		// A variant identical to the typed text has nothing to insert.
		if ranked[left].typed != ranked[right].typed {
			return ranked[right].typed
		}
		// How well the typed words match beats how often a variant ran, so
		// "cd op" prefers ".../Ops" over a busier path that merely contains "op".
		if ranked[left].quality != ranked[right].quality {
			return ranked[left].quality > ranked[right].quality
		}
		if ranked[left].Uses != ranked[right].Uses {
			return ranked[left].Uses > ranked[right].Uses
		}
		if ranked[left].Score != ranked[right].Score {
			return ranked[left].Score > ranked[right].Score
		}
		if ranked[left].LastRun != ranked[right].LastRun {
			return ranked[left].LastRun > ranked[right].LastRun
		}
		return ranked[left].Command < ranked[right].Command
	})
	if limit < 0 {
		limit = 0
	}
	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	result := make([]model.Candidate, len(ranked))
	for index := range ranked {
		result[index] = ranked[index].Candidate
	}
	return result
}
