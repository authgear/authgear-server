package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// quotationMarks lists the quotation marks each language may use: the CLDR
// primary and alternate quotation delimiters.
var quotationMarks = map[string]string{
	"de":     "„“‚‘",
	"el":     "«»“”",
	"en":     "“”‘’",
	"es":     "“”‘’",
	"es-419": "“”‘’",
	"es-ES":  "“”‘’",
	"fil":    "“”‘’",
	"fr":     "«»",
	"id":     "“”‘’",
	"it":     "«»“”",
	"ja":     "「」『』",
	"ko":     "“”‘’",
	"ms":     "“”‘’",
	"nl":     "‘’",
	"pl":     "„”«»",
	"pt":     "“”‘’",
	"pt-BR":  "“”‘’",
	"pt-PT":  "«»“”",
	"th":     "“”‘’",
	"vi":     "“”‘’",
	"zh-CN":  "“”‘’",
	"zh-HK":  "「」『』",
	"zh-TW":  "「」『』",
}

// doubleQuotationMarks are checked against quotationMarks. Single marks are
// not, because ’ is also the apostrophe.
const doubleQuotationMarks = "“”„«»「」『』"

// Keys whose values come from CLDR or are shown identically in every language.
var exemptKeyPrefixes = []string{"territory-", "language-"}

var (
	nonTextRegexp = regexp.MustCompile(`<[^>]*>|\{\{.*?\}\}|&[A-Za-z]+;|&#[0-9]+;`)
	urlRegexp     = regexp.MustCompile(`[a-z][a-z0-9+.-]*://\S*`)

	mojibakeRegexp = regexp.MustCompile(`\pL\?\?\pL|\x{FFFD}`)

	cjkASCIIPunctuationRegexp = regexp.MustCompile(
		`[\p{Han}\p{Hiragana}\p{Katakana}\x{3000}-\x{303F}\x{FF00}-\x{FFEF}] ?[,!?:;()]|[,!?:;()] ?[\p{Han}\p{Hiragana}\p{Katakana}]`,
	)

	frBeforeSemicolonRegexp = regexp.MustCompile(`[^\x{202F};!?]([;!?])`)
	frBeforeColonRegexp     = regexp.MustCompile(`[^\x{A0}0-9]:`)
	frAfterGuillemetRegexp  = regexp.MustCompile(`«[^\x{A0}]`)
	frBeforeGuillemetRegexp = regexp.MustCompile(`[^\x{A0}]»`)

	elLatinQuestionMarkRegexp = regexp.MustCompile(`\p{Greek}\s?\?`)
)

// visibleText removes HTML tags, Go template actions, HTML entities and URLs,
// leaving the text a user reads.
func visibleText(value string) string {
	value = nonTextRegexp.ReplaceAllString(value, "")
	return urlRegexp.ReplaceAllString(value, " ")
}

type regexpRule struct {
	Regexp *regexp.Regexp
	// Message is formatted with the matched text.
	Message string
}

var cjkRules = []regexpRule{
	{cjkASCIIPunctuationRegexp, "uses ASCII punctuation in %q; use the full-width form"},
}

var frRules = []regexpRule{
	{frBeforeSemicolonRegexp, "%q: put U+202F (narrow no-break space) before ; ! ?"},
	{frBeforeColonRegexp, "%q: put U+00A0 (no-break space) before :"},
	{frAfterGuillemetRegexp, "%q: put U+00A0 (no-break space) after «"},
	{frBeforeGuillemetRegexp, "%q: put U+00A0 (no-break space) before »"},
}

var elRules = []regexpRule{
	{elLatinQuestionMarkRegexp, "uses ? in %q; Greek uses ; as the question mark"},
}

func lintPunctuation(lang string, key string, value string) (problems []string) {
	for _, prefix := range exemptKeyPrefixes {
		if strings.HasPrefix(key, prefix) {
			return nil
		}
	}

	if strings.Contains(value, `\`) {
		problems = append(problems, `contains a backslash; it is likely an extra escape`)
	}
	if m := mojibakeRegexp.FindString(value); m != "" {
		problems = append(problems, fmt.Sprintf("contains broken characters %q; restore the original letters", m))
	}

	text := visibleText(value)
	problems = append(problems, lintQuotationMarks(lang, text)...)

	switch {
	case lang == "ja" || strings.HasPrefix(lang, "zh"):
		problems = append(problems, lintRegexpRules(cjkRules, text)...)
	case lang == "fr":
		problems = append(problems, lintRegexpRules(frRules, text)...)
	case lang == "el":
		problems = append(problems, lintRegexpRules(elRules, text)...)
	case lang == "es" || strings.HasPrefix(lang, "es-"):
		problems = append(problems, lintSpanishOpeningMarks(text)...)
	}

	return problems
}

func lintQuotationMarks(lang string, text string) (problems []string) {
	marks, ok := quotationMarks[lang]
	if !ok {
		return []string{fmt.Sprintf("no quotation marks configured for %v; add its CLDR quotation delimiters to quotationMarks", lang)}
	}
	if strings.Contains(text, `"`) {
		problems = append(problems, fmt.Sprintf("uses ASCII double quotes; use %v", marks))
	}
	for _, r := range text {
		if strings.ContainsRune(doubleQuotationMarks, r) && !strings.ContainsRune(marks, r) {
			problems = append(problems, fmt.Sprintf("uses quotation mark %q; use %v", r, marks))
			break
		}
	}
	return problems
}

func lintRegexpRules(rules []regexpRule, text string) (problems []string) {
	for _, rule := range rules {
		if m := rule.Regexp.FindString(text); m != "" {
			problems = append(problems, fmt.Sprintf(rule.Message, m))
		}
	}
	return problems
}

func lintSpanishOpeningMarks(text string) (problems []string) {
	if strings.Count(text, "?") != strings.Count(text, "¿") {
		problems = append(problems, "every ? needs an opening ¿")
	}
	if strings.Count(text, "!") != strings.Count(text, "¡") {
		problems = append(problems, "every ! needs an opening ¡")
	}
	return problems
}

func flattenTranslations(prefix string, value any, out map[string]string) {
	switch v := value.(type) {
	case map[string]any:
		for k, child := range v {
			if prefix != "" {
				k = prefix + "." + k
			}
			flattenTranslations(k, child, out)
		}
	case string:
		out[prefix] = v
	}
}

type errPunctuation struct {
	Problems []string
}

func (e errPunctuation) Error() string {
	return "The following translations have punctuation problems:\n" + strings.Join(e.Problems, "\n")
}

func lintPunctuationFiles() error {
	var paths []string
	for _, pattern := range []string{
		"./resources/authgear/templates/*/translation.json",
		"./resources/authgear/templates/*/messages/translation.json",
	} {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return err
		}
		paths = append(paths, matches...)
	}

	var problems []string
	for _, path := range paths {
		rel, err := filepath.Rel("./resources/authgear/templates", path)
		if err != nil {
			return err
		}
		lang := strings.SplitN(filepath.ToSlash(rel), "/", 2)[0]

		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var jsonObject any
		if err := json.Unmarshal(b, &jsonObject); err != nil {
			return fmt.Errorf("%v: %w", path, err)
		}
		values := make(map[string]string)
		flattenTranslations("", jsonObject, values)

		for key, value := range values {
			for _, p := range lintPunctuation(lang, key, value) {
				problems = append(problems, fmt.Sprintf("  %v: %v: %v", path, key, p))
			}
		}
	}

	if len(problems) > 0 {
		sort.Strings(problems)
		return errPunctuation{Problems: problems}
	}
	return nil
}
