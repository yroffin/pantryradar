package domain

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// LabelName is the product name read in a receipt label.
type LabelName struct {
	// Words are those kept, in printed order, abbreviations spelled out.
	Words []string
	// Quantity is what the package holds: "x12", "2x25cl", "x6 300g". It may be empty.
	Quantity string
	// ToCheck lists the words that may be cut short, or that have several meanings.
	ToCheck []string
}

// String gives the words, then the quantity, within MaxNameLength. The last words go first,
// never the quantity. It is empty when the label holds no word.
func (n LabelName) String() string {
	if len(n.Words) == 0 {
		return ""
	}
	tail := ""
	if n.Quantity != "" {
		tail = " " + n.Quantity
	}
	room := MaxNameLength - utf8.RuneCountInString(tail)
	words := n.Words
	for len(words) > 1 && utf8.RuneCountInString(strings.Join(words, " ")) > room {
		words = words[:len(words)-1]
	}
	name := []rune(strings.Join(words, " "))
	return string(name[:min(len(name), room)]) + tail
}

const number = `\d+(?:[.,]\d+)?`

var (
	packPattern  = regexp.MustCompile(`(\d+) ?X ?(` + number + `) ?(KG|K|GR|G|ML|CL|L)\b`)
	sizePattern  = regexp.MustCompile(`(` + number + `) ?(KG|K|GR|G|ML|CL|L)\b`)
	countPattern = regexp.MustCompile(`(?:\bX |X)(\d+)\b`)
	leadPattern  = regexp.MustCompile(`^(\d+) X `)
	// noise is what is stuck to a quantity or a rate without being one.
	noise = regexp.MustCompile(`\+/-|\+\d+ OFFERTS?`)
)

// units gives the printed forms of a unit, the one kept in names, and its size in grams or
// millilitres.
var units = map[string]struct {
	name        string
	grams, mils float64
}{
	"KG": {"kg", 1000, 0}, "K": {"kg", 1000, 0}, "GR": {"g", 1, 0}, "G": {"g", 1, 0},
	"L": {"l", 0, 1000}, "CL": {"cl", 0, 10}, "ML": {"ml", 0, 1},
}

// ReadLabel turns a receipt label into a product name. It never guesses: what the
// vocabulary does not know is kept as printed.
func ReadLabel(label, department string) LabelName {
	text := strings.ToUpper(strings.Join(strings.Fields(label), " "))
	text = strings.TrimSpace(strings.TrimSuffix(text, "(T)"))
	text = noise.ReplaceAllString(text, " ")
	text = strings.ReplaceAll(text, "%", "% ") // 20%MG
	rest, quantity, _ := takeQuantity(text)

	name := LabelName{Quantity: quantity}
	tokens := tokenize(rest)
	for i := 0; i < len(tokens); {
		entry, size, known := lookUp(tokens[i:], department)
		if known {
			name.Words = append(name.Words, strings.Fields(entry)...)
			i += size
			continue
		}
		token := tokens[i]
		word := accented(token.text)
		name.Words = append(name.Words, word)
		_, ambiguous := byDepartment[Fold(token.text)]
		if (token.cut || ambiguous) && strings.ContainsFunc(word, unicode.IsLetter) && !slices.Contains(name.ToCheck, word) {
			name.ToCheck = append(name.ToCheck, word)
		}
		i++
	}
	for len(name.Words) > 1 && linking[name.Words[len(name.Words)-1]] {
		name.Words = name.Words[:len(name.Words)-1]
	}
	// A rate or a number alone names nothing.
	if !slices.ContainsFunc(name.Words, hasLetter) {
		name.Words, name.ToCheck = nil, nil
	}
	return name
}

// accented gives back the accents of a word after an elision: L'EPEAUTRE.
func accented(printed string) string {
	word := strings.ToLower(printed)
	before, after, elided := strings.Cut(word, "'")
	if known := vocabulary[Fold(after)]; elided && known != "" {
		return before + "'" + known
	}
	return word
}

func hasLetter(word string) bool { return strings.ContainsFunc(word, unicode.IsLetter) }

// Content is what one package holds, 0 for what is not known.
type Content struct {
	Pieces      int
	Grams       float64
	Millilitres float64
}

// ContentOf reads the content of a product in its name.
func ContentOf(name string) Content {
	_, _, content := takeQuantity(strings.ToUpper(name))
	return content
}

// takeQuantity removes the quantity of an upper case text: a count, a size, or both.
func takeQuantity(text string) (rest, quantity string, content Content) {
	var parts []string
	if m := leadPattern.FindStringSubmatch(text); m != nil && !packPattern.MatchString(text) {
		content.Pieces = int(decimal(m[1]))
		parts = append(parts, "x"+m[1])
		text = text[len(m[0]):]
	}
	size := ""
	if at := last(packPattern, text); at != nil {
		count, each, unit := text[at[2]:at[3]], text[at[4]:at[5]], units[text[at[6]:at[7]]]
		content.Pieces = int(decimal(count))
		content.Grams, content.Millilitres = decimal(count)*decimal(each)*unit.grams, decimal(count)*decimal(each)*unit.mils
		size = count + "x" + comma(each) + unit.name
		text = text[:at[0]] + " " + text[at[1]:]
	} else if at := last(sizePattern, text); at != nil {
		each, unit := text[at[2]:at[3]], units[text[at[4]:at[5]]]
		content.Grams, content.Millilitres = decimal(each)*unit.grams, decimal(each)*unit.mils
		size = comma(each) + unit.name
		text = text[:at[0]] + " " + text[at[1]:]
	}
	if at := last(countPattern, text); at != nil && len(parts) == 0 {
		count := text[at[2]:at[3]]
		if content.Pieces == 0 {
			content.Pieces = int(decimal(count))
		}
		parts = append(parts, "x"+count)
		text = text[:at[0]] + " " + text[at[1]:]
	}
	if size != "" {
		parts = append(parts, size)
	}
	return text, strings.Join(parts, " "), content
}

func last(pattern *regexp.Regexp, text string) []int {
	all := pattern.FindAllStringSubmatchIndex(text, -1)
	if len(all) == 0 {
		return nil
	}
	return all[len(all)-1]
}

func comma(value string) string { return strings.ReplaceAll(value, ".", ",") }

// decimal reads the digits matched by the patterns above.
func decimal(value string) float64 {
	whole, fraction := 0.0, 0.0
	scale, after := 1.0, false
	for _, r := range value {
		if r == '.' || r == ',' {
			after = true
			continue
		}
		digit := float64(r - '0')
		if after {
			scale *= 10
			fraction = fraction*10 + digit
		} else {
			whole = whole*10 + digit
		}
	}
	return whole + fraction/scale
}

// token is a printed word. cut tells that a dot follows it: it may be an abbreviation.
type token struct {
	text string
	cut  bool
}

func tokenize(text string) []token {
	var out []token
	runes := []rune(text)
	start := 0
	add := func(end int, cut bool) {
		word := strings.TrimFunc(string(runes[start:end]), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '%' && r != '°'
		})
		if word != "" {
			out = append(out, token{word, cut})
		}
		start = end + 1
	}
	digit := func(i int) bool { return i >= 0 && i < len(runes) && unicode.IsDigit(runes[i]) }
	for i, r := range runes {
		switch {
		case r == ' ', r == '.':
			add(i, r == '.')
		case r == '/' && !(digit(i-1) && digit(i+1)): // 1/2 is one word
			add(i, false)
		}
	}
	add(len(runes), false)
	return out
}

// lookUp finds the longest entry of the vocabulary at the start of the tokens. It returns
// the words it stands for, "" when they are left out, and the number of tokens used.
func lookUp(tokens []token, department string) (string, int, bool) {
	for size := min(3, len(tokens)); size > 0; size-- {
		words := make([]string, size)
		for i := range words {
			words[i] = Fold(tokens[i].text)
		}
		key := strings.Join(words, " ")
		for _, meaning := range byDepartment[key] {
			if strings.Contains(Fold(department), Fold(meaning.department)) {
				return meaning.words, size, true
			}
		}
		if words, ok := vocabulary[key]; ok {
			return words, size, true
		}
	}
	return "", 0, false
}

var unaccented = strings.NewReplacer(
	"à", "a", "â", "a", "ä", "a", "á", "a", "ã", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"î", "i", "ï", "i", "í", "i", "ô", "o", "ö", "o", "ó", "o", "ù", "u", "û", "u", "ü", "u", "ú", "u",
	"ÿ", "y", "ñ", "n", "œ", "oe", "æ", "ae", "’", "'",
	"\u0300", "", "\u0301", "", "\u0302", "", "\u0308", "", "\u0327", "")

// Fold gives the form used to compare names: lower case, without accents.
func Fold(text string) string {
	return unaccented.Replace(strings.ToLower(strings.Join(strings.Fields(text), " ")))
}

// SameName tells whether two names are the same, whatever the case and the accents.
func SameName(a, b string) bool { return Fold(a) == Fold(b) }

// comparable gives the words of a name without quantity, folded and in the singular.
func comparable(name string) []string {
	text, _, _ := takeQuantity(strings.ToUpper(name))
	words := strings.Fields(Fold(text))
	for i, w := range words {
		if len(w) > 3 && (strings.HasSuffix(w, "s") || strings.HasSuffix(w, "x")) {
			words[i] = w[:len(w)-1]
		}
	}
	return words
}
