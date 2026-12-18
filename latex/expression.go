// Порт рядок у рядок PHP-класів App\Support\Math\LatexExpression і
// App\Support\Math\LatexParseException (Laravel-версія «Клітинки»): нормалізація,
// токенізатор і парсер у дерево. Обчислення дерева — у evaluate.go.
package latex

import (
	"errors"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Шкільний вираз у LaTeX (так його віддає MathLive) — розібраний у дерево, яке
// можна обчислити для будь-яких значень змінних. Потрібен, щоб порівнювати
// відповідь учня з правильною підстановкою чисел, а не текстом.
//
// Розуміє: числа (з крапкою чи комою), змінні (`x`, `x_1`, грецькі літери;
// `e` — число e), `+ - * /`, `\cdot`, `\times`, `\div`, неявне множення (`2x`,
// `2(x+1)`), степені `^`, дужки `()`, `[]`, `{}`, `\left`/`\right`, `\frac`,
// `\sqrt`, `\sqrt[n]`, модуль `|x|`, `\pi`, тригонометрію, `\ln`, `\log`,
// `\log_{b}`, і одну рівність `=`.
//
// Текст пише учень, тому: нічого не виконується як код, довжина й глибина
// вкладеності обмежені, а все незнайоме — це «не розібралось» (false), а не
// помилка сервера.

// ErrParse — PHP LatexParseException: вираз не вдалося розібрати. Назовні не
// виходить: Parse повертає false, і відповідь іде на перевірку викладачу.
var ErrParse = errors.New("latex: expression could not be parsed")

// MaxLength — найдовший вираз у символах (PHP mb_strlen) сирого вводу.
const MaxLength = 500

const maxDepth = 60

var functions = []string{
	"sin", "cos", "tan", "tg", "cot", "ctg", "sec", "csc",
	"arcsin", "arccos", "arctan", "arctg", "ln", "log", "lg", "exp",
}

var greek = []string{
	"alpha", "beta", "gamma", "delta", "epsilon", "varepsilon", "zeta", "eta", "theta", "vartheta",
	"iota", "kappa", "lambda", "mu", "nu", "xi", "rho", "sigma", "tau", "upsilon", "phi", "varphi",
	"chi", "psi", "omega", "Gamma", "Delta", "Theta", "Lambda", "Xi", "Sigma", "Phi", "Psi", "Omega",
}

// Node — вузол дерева; відповідає PHP-масиву `[тип, …]`:
//
//	num  — ['num', Value]
//	var  — ['var', Name]
//	neg, abs — [Op, A]
//	add, sub, mul, div, pow, eq — [Op, A, B]
//	root — ['root', A (підкореневе), B (показник або nil)]
//	func — ['func', Name, A (аргумент), B (основа логарифма або nil)]
type Node struct {
	Op    string
	Value float64
	Name  string
	A, B  *Node
}

// Equal — PHP `$tree === $other` для дерев: ті самі типи, порядок і значення
// (float порівнюються через ==, як `===` у PHP).
func Equal(a, b *Node) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.Op == b.Op && a.Value == b.Value && a.Name == b.Name && Equal(a.A, b.A) && Equal(a.B, b.B)
}

// Expression — розібраний вираз.
type Expression struct {
	Tree      *Node
	Variables []string
}

type token struct {
	kind    string
	value   string  // op/open/close/… символ, імʼя змінної чи функції
	num     float64 // для num
	text    string  // для num: вихідний запис (PHP $token[2])
	hasText bool
}

type parser struct {
	tokens   []token
	position int
	depth    int
	openBars int
}

// Parse — PHP LatexExpression::parse; false там, де PHP повертає null.
func Parse(latex string) (*Expression, bool) {
	if utf8.RuneCountInString(latex) > MaxLength {
		return nil, false
	}

	p := &parser{}

	tokens, err := p.tokenize(normalize(latex))
	if err != nil {
		return nil, false
	}
	p.tokens = tokens

	if len(p.tokens) == 0 {
		return nil, false
	}

	tree, err := p.parseRelation()
	if err != nil || p.position != len(p.tokens) {
		return nil, false
	}

	variables := map[string]bool{}
	collectVariables(tree, variables)
	names := make([]string, 0, len(variables))
	for name := range variables {
		names = append(names, name)
	}
	// ksort: імена починаються з літери, тож PHP порівнює їх як рядки (strcmp).
	sort.Strings(names)

	return &Expression{Tree: tree, Variables: names}, true
}

// IsEquation — чи це рівність.
func (e *Expression) IsEquation() bool {
	return e.Tree.Op == "eq"
}

func normalize(latex string) string {
	text := phpTrim(latex)

	for _, pair := range [][2]string{
		{"−", "-"}, {"–", "-"}, {"·", "*"}, {"×", "*"}, {"÷", "/"}, {"π", "\\pi "}, {"{,}", "."},
	} {
		text = strings.ReplaceAll(text, pair[0], pair[1])
	}

	// Цілі команди, а не префікси: `\cdotp` чи `\cdots` — не `\cdot`.
	// PHP: '/\\\\(dfrac|tfrac|cdot|times|ast|div)(?![a-zA-Z])/'.
	text = replaceCommands(text, func(name string) (string, bool) {
		switch name {
		case "dfrac", "tfrac":
			return "\\frac", true
		case "div":
			return "/", true
		case "cdot", "times", "ast":
			return "*", true
		}

		return "", false
	})

	// `\operatorname{sin}` → `\sin`: так MathLive іноді пише назви функцій.
	text = replaceOperatorName(text)

	// Розміри дужок нічого не значать: `\left(` — це просто `(`.
	text = replaceCommands(text, func(name string) (string, bool) {
		switch name {
		case "left", "right", "mleft", "mright", "bigl", "bigr", "Bigl", "Bigr", "biggl", "biggr", "big", "Big", "bigg":
			return "", true
		}

		return "", false
	})

	// Відступи. PHP: '/\\\\(?:[,:;!> ]|quad(?![a-zA-Z])|qquad(?![a-zA-Z]))|~/'.
	text = replaceSpacing(text)

	// Десяткова кома між цифрами: `0,75`. PHP: '/(?<=\d),(?=\d)/'.
	b := []byte(text)
	for i := 1; i+1 < len(text); i++ {
		if text[i] == ',' && isDigit(text[i-1]) && isDigit(text[i+1]) {
			b[i] = '.'
		}
	}

	return string(b)
}

// replaceCommands — `\(a|b|…)(?![a-zA-Z])`: альтернатива з негативним
// переглядом уперед збігається, лише коли вона — увесь ряд літер після `\`.
func replaceCommands(text string, replace func(string) (string, bool)) string {
	var b strings.Builder
	for i := 0; i < len(text); {
		if text[i] == '\\' {
			end := lettersEnd(text, i+1)
			if r, ok := replace(text[i+1 : end]); ok && end > i+1 {
				b.WriteString(r)
				i = end

				continue
			}
		}
		b.WriteByte(text[i])
		i++
	}

	return b.String()
}

// replaceOperatorName — PHP: '/\\\\operatorname\{([a-zA-Z]+)\}/' → '\\$1 '.
func replaceOperatorName(text string) string {
	const prefix = "\\operatorname{"
	var b strings.Builder
	for i := 0; i < len(text); {
		if strings.HasPrefix(text[i:], prefix) {
			start := i + len(prefix)
			end := lettersEnd(text, start)
			if end > start && end < len(text) && text[end] == '}' {
				b.WriteByte('\\')
				b.WriteString(text[start:end])
				b.WriteByte(' ')
				i = end + 1

				continue
			}
		}
		b.WriteByte(text[i])
		i++
	}

	return b.String()
}

func replaceSpacing(text string) string {
	var b strings.Builder
	for i := 0; i < len(text); {
		if text[i] == '~' {
			b.WriteByte(' ')
			i++

			continue
		}
		if text[i] == '\\' && i+1 < len(text) {
			if strings.IndexByte(",:;!> ", text[i+1]) >= 0 {
				b.WriteByte(' ')
				i += 2

				continue
			}
			end := lettersEnd(text, i+1)
			if name := text[i+1 : end]; name == "quad" || name == "qquad" {
				b.WriteByte(' ')
				i = end

				continue
			}
		}
		b.WriteByte(text[i])
		i++
	}

	return b.String()
}

func lettersEnd(text string, i int) int {
	for i < len(text) && isAlpha(text[i]) {
		i++
	}

	return i
}

func (p *parser) tokenize(text string) ([]token, error) {
	var tokens []token
	length := len(text)
	i := 0

	for i < length {
		char := text[i]

		if isSpace(char) {
			i++

			continue
		}

		if isDigit(char) || (char == '.' && i+1 < length && isDigit(text[i+1])) {
			match := matchNumber(text, i)
			i += len(match)

			// `1.2.3` — не число, а помилка запису.
			if i < length && text[i] == '.' {
				return nil, ErrParse
			}

			tokens = append(tokens, token{kind: "num", num: phpFloat(match), text: match, hasText: true})

			continue
		}

		if isAlpha(char) {
			// У шкільній математиці `e` — це число e, як і `\exponentialE` з MathLive.
			if char == 'e' && !(i+1 < length && text[i+1] == '_') {
				tokens = append(tokens, token{kind: "num", num: math.E})
			} else {
				tokens = append(tokens, token{kind: "var", value: string(char)})
			}
			i++

			continue
		}

		if char == '\\' {
			end := lettersEnd(text, i+1)
			if end == i+1 {
				return nil, ErrParse
			}

			t, err := commandToken(text[i+1 : end])
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, t)
			i = end

			continue
		}

		var t token
		switch char {
		case '+', '-', '*', '/', '^', '_', '=':
			t = token{kind: "op", value: string(char)}
		case '(', '[':
			t = token{kind: "open", value: string(char)}
		case ')', ']':
			t = token{kind: "close", value: string(char)}
		case '{':
			t = token{kind: "lbrace", value: string(char)}
		case '}':
			t = token{kind: "rbrace", value: string(char)}
		case '|':
			t = token{kind: "bar", value: string(char)}
		default:
			return nil, ErrParse
		}
		tokens = append(tokens, t)
		i++
	}

	return tokens, nil
}

// matchNumber — PHP preg_match('/\d*\.?\d+|\d+\.?/A', …) з місця i. Перша
// альтернатива завжди збігається (токенізатор заходить сюди лише з цифри чи
// `.цифра`): цифри, а далі `.цифри`, якщо після крапки є цифра.
func matchNumber(text string, i int) string {
	j := i
	for j < len(text) && isDigit(text[j]) {
		j++
	}
	if j+1 < len(text) && text[j] == '.' && isDigit(text[j+1]) {
		j++
		for j < len(text) && isDigit(text[j]) {
			j++
		}
	}

	return text[i:j]
}

func commandToken(name string) (token, error) {
	switch {
	case name == "frac":
		return token{kind: "frac"}, nil
	case name == "sqrt":
		return token{kind: "sqrt"}, nil
	case name == "pi":
		return token{kind: "num", num: math.Pi}, nil
	case name == "exponentialE":
		return token{kind: "num", num: math.E}, nil
	case name == "vert" || name == "lvert" || name == "rvert":
		return token{kind: "bar", value: "|"}, nil
	case name == "lbrack":
		return token{kind: "open", value: "["}, nil
	case name == "rbrack":
		return token{kind: "close", value: "]"}, nil
	case name == "lparen":
		return token{kind: "open", value: "("}, nil
	case name == "rparen":
		return token{kind: "close", value: ")"}, nil
	case slices.Contains(functions, name):
		return token{kind: "func", value: name}, nil
	case slices.Contains(greek, name):
		return token{kind: "var", value: name}, nil
	}

	return token{}, ErrParse
}

func (p *parser) parseRelation() (*Node, error) {
	left, err := p.parseSum()
	if err != nil {
		return nil, err
	}

	if !p.accept("op", "=") {
		return left, nil
	}

	right, err := p.parseSum()
	if err != nil {
		return nil, err
	}

	return &Node{Op: "eq", A: left, B: right}, nil
}

func (p *parser) parseSum() (*Node, error) {
	node, err := p.parseProduct()
	if err != nil {
		return nil, err
	}

	for {
		var op string
		if p.accept("op", "+") {
			op = "add"
		} else if p.accept("op", "-") {
			op = "sub"
		} else {
			return node, nil
		}

		right, err := p.parseProduct()
		if err != nil {
			return nil, err
		}
		node = &Node{Op: op, A: node, B: right}
	}
}

func (p *parser) parseProduct() (*Node, error) {
	node, err := p.parseUnary()
	if err != nil {
		return nil, err
	}

	for {
		var right *Node
		var op string
		if p.accept("op", "*") {
			op = "mul"
			right, err = p.parseUnary()
		} else if p.accept("op", "/") {
			op = "div"
			right, err = p.parseUnary()
		} else if p.startsFactor() {
			// Неявне множення: `2x`, `3(x+1)`, `x\sqrt{2}`.
			op = "mul"
			right, err = p.parsePower()
		} else {
			return node, nil
		}
		if err != nil {
			return nil, err
		}
		node = &Node{Op: op, A: node, B: right}
	}
}

func (p *parser) parseUnary() (*Node, error) {
	if p.accept("op", "-") {
		inner, err := p.parseUnary()
		if err != nil {
			return nil, err
		}

		return &Node{Op: "neg", A: inner}, nil
	}

	if p.accept("op", "+") {
		return p.parseUnary()
	}

	return p.parsePower()
}

func (p *parser) parsePower() (*Node, error) {
	base, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}

	if !p.accept("op", "^") {
		return base, nil
	}

	exponent, err := p.parseScript()
	if err != nil {
		return nil, err
	}

	if p.peekIs("op", "^") {
		return nil, ErrParse
	}

	return &Node{Op: "pow", A: base, B: exponent}, nil
}

// parseScript — показник степеня чи аргумент `\frac`: група `{…}` або один
// символ. У LaTeX `x^23` — це `x²·3`, тому з числа береться лише перша цифра.
func (p *parser) parseScript() (*Node, error) {
	if p.accept("lbrace", "") {
		return p.parseGroupRest("rbrace", "")
	}

	if p.position < len(p.tokens) {
		t := p.tokens[p.position]
		if t.kind == "num" && t.hasText && len(t.text) > 1 {
			rest := t.text[1:]
			p.tokens[p.position] = token{kind: "num", num: phpFloat(rest), text: rest, hasText: true}

			return &Node{Op: "num", Value: phpFloat(t.text[:1])}, nil
		}
	}

	if p.accept("op", "-") {
		inner, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}

		return &Node{Op: "neg", A: inner}, nil
	}

	return p.parsePrimary()
}

func (p *parser) parsePrimary() (*Node, error) {
	p.depth++
	defer func() { p.depth-- }()

	if p.depth > maxDepth {
		return nil, ErrParse
	}

	return p.primary()
}

func (p *parser) primary() (*Node, error) {
	if p.position >= len(p.tokens) {
		return nil, ErrParse
	}
	t := p.tokens[p.position]
	p.position++

	switch t.kind {
	case "num":
		return &Node{Op: "num", Value: t.num}, nil

	case "var":
		sub, err := p.parseSubscript()
		if err != nil {
			return nil, err
		}

		return &Node{Op: "var", Name: t.value + sub}, nil

	case "open":
		closing := "]"
		if t.value == "(" {
			closing = ")"
		}

		return p.parseGroupRest("close", closing)

	case "lbrace":
		return p.parseGroupRest("rbrace", "")

	case "bar":
		p.openBars++
		inner, err := p.parseSum()
		if err != nil {
			return nil, err
		}
		p.openBars--
		if err := p.expect("bar", ""); err != nil {
			return nil, err
		}

		return &Node{Op: "abs", A: inner}, nil

	case "frac":
		num, err := p.parseScript()
		if err != nil {
			return nil, err
		}
		den, err := p.parseScript()
		if err != nil {
			return nil, err
		}

		return &Node{Op: "div", A: num, B: den}, nil

	case "sqrt":
		var index *Node

		if p.accept("open", "[") {
			var err error
			index, err = p.parseGroupRest("close", "]")
			if err != nil {
				return nil, err
			}
		}

		radicand, err := p.parseScript()
		if err != nil {
			return nil, err
		}

		return &Node{Op: "root", A: radicand, B: index}, nil

	case "func":
		return p.parseFunction(t.value)
	}

	return nil, ErrParse
}

// parseFunction — `\sin x`, `\sin(x)`, `\sin^{2}x`, `\log_{2}8`.
func (p *parser) parseFunction(name string) (*Node, error) {
	var base, power *Node
	var err error

	for i := 0; i < 2; i++ {
		if base == nil && p.accept("op", "_") {
			if base, err = p.parseScript(); err != nil {
				return nil, err
			}
		} else if power == nil && p.accept("op", "^") {
			if power, err = p.parseScript(); err != nil {
				return nil, err
			}
		}
	}

	var argument *Node
	if p.peekIs("open", "") {
		argument, err = p.parsePrimary()
	} else {
		argument, err = p.parseBareArgument()
	}
	if err != nil {
		return nil, err
	}

	node := &Node{Op: "func", Name: name, A: argument, B: base}

	if power == nil {
		return node, nil
	}

	return &Node{Op: "pow", A: node, B: power}, nil
}

// parseBareArgument — аргумент без дужок, як пишуть у зошиті: `\sin 2x` — це
// sin(2x), а не sin(2)·x. Беремо числа, змінні й степені поспіль; знак, дужка
// чи інша функція аргумент завершують (`\sin x\cos x` — добуток двох функцій).
func (p *parser) parseBareArgument() (*Node, error) {
	node, err := p.parsePower()
	if err != nil {
		return nil, err
	}

	for p.peekIs("num", "") || p.peekIs("var", "") {
		right, err := p.parsePower()
		if err != nil {
			return nil, err
		}
		node = &Node{Op: "mul", A: node, B: right}
	}

	return node, nil
}

// parseSubscript — `x_1`, `x_{12}` — частина імені змінної.
func (p *parser) parseSubscript() (string, error) {
	if !p.accept("op", "_") {
		return "", nil
	}

	if !p.accept("lbrace", "") {
		part, err := p.subscriptPart()
		if err != nil {
			return "", err
		}

		return "_" + part, nil
	}

	name := ""

	for !p.accept("rbrace", "") {
		part, err := p.subscriptPart()
		if err != nil {
			return "", err
		}
		name += part
	}

	return "_" + name, nil
}

// subscriptPart — `$this->tokens[$this->position++]`, лише num чи var;
// повертає `$token[2] ?? $token[1]` як рядок.
func (p *parser) subscriptPart() (string, error) {
	if p.position >= len(p.tokens) {
		p.position++

		return "", ErrParse
	}
	t := p.tokens[p.position]
	p.position++

	switch {
	case t.kind == "num" && t.hasText:
		return t.text, nil
	case t.kind == "num":
		return phpFloatString(t.num), nil
	case t.kind == "var":
		return t.value, nil
	}

	return "", ErrParse
}

func (p *parser) parseGroupRest(closing, value string) (*Node, error) {
	bars := p.openBars
	p.openBars = 0
	node, err := p.parseSum()
	if err != nil {
		return nil, err
	}
	p.openBars = bars
	if err := p.expect(closing, value); err != nil {
		return nil, err
	}

	return node, nil
}

func (p *parser) startsFactor() bool {
	if p.position >= len(p.tokens) {
		return false
	}
	t := p.tokens[p.position]

	// Усередині модуля `|` закриває його, а не відкриває новий.
	if t.kind == "bar" {
		return p.openBars == 0
	}

	switch t.kind {
	case "num", "var", "open", "lbrace", "frac", "sqrt", "func":
		return true
	}

	return false
}

// accept / peekIs / expect: value "" — PHP `null` (будь-яке значення).
func (p *parser) accept(kind, value string) bool {
	if !p.peekIs(kind, value) {
		return false
	}

	p.position++

	return true
}

func (p *parser) peekIs(kind, value string) bool {
	if p.position >= len(p.tokens) {
		return false
	}
	t := p.tokens[p.position]

	return t.kind == kind && (value == "" || t.value == value)
}

func (p *parser) expect(kind, value string) error {
	if !p.accept(kind, value) {
		return ErrParse
	}

	return nil
}

func collectVariables(node *Node, variables map[string]bool) {
	if node == nil {
		return
	}

	if node.Op == "var" {
		variables[node.Name] = true

		return
	}

	collectVariables(node.A, variables)
	collectVariables(node.B, variables)
}

// phpFloat — PHP `(float) $s` для запису з цифр і щонайбільше однієї крапки
// (`1.` = 1, `.5` = 0,5, `.` = 0). Переповнення дає INF, як zend_strtod.
func phpFloat(s string) float64 {
	s = strings.TrimSuffix(s, ".")
	if s == "" {
		return 0
	}
	if s[0] == '.' {
		s = "0" + s
	}
	v, _ := strconv.ParseFloat(s, 64)

	return v
}

// phpFloatString — PHP `'_' . $float` (ini precision = 14, формат %.14G). Сюди
// потрапляють лише M_E і M_PI (`x_e`, `x_\pi`): «2.718281828459», «3.1415926535898».
func phpFloatString(v float64) string {
	return strconv.FormatFloat(v, 'g', 14, 64)
}

func phpTrim(s string) string {
	return strings.Trim(s, " \t\n\r\x00\x0B")
}

// ctype_* у PHP — ASCII-тести одного байта.
func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func isAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}
