// Тести порту PHP App\Support\Math\LatexExpression: форма дерева, змінні,
// межі та обчислення. Основна таблиця — у answercheck (CheckAnswerTest.php).
package latex_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	"app/latex"
)

func num(v float64) *latex.Node     { return &latex.Node{Op: "num", Value: v} }
func variable(n string) *latex.Node { return &latex.Node{Op: "var", Name: n} }
func bin(op string, a, b *latex.Node) *latex.Node {
	return &latex.Node{Op: op, A: a, B: b}
}

func TestTreeShape(t *testing.T) {
	cases := []struct {
		latex string
		tree  *latex.Node
	}{
		// У LaTeX `x^23` — це `x²·3`.
		{`x^23`, bin("mul", bin("pow", variable("x"), num(2)), num(3))},
		{`2x`, bin("mul", num(2), variable("x"))},
		{`\sin 2x`, &latex.Node{Op: "func", Name: "sin", A: bin("mul", num(2), variable("x"))}},
		{`\log_{2}8`, &latex.Node{Op: "func", Name: "log", A: num(8), B: num(2)}},
		{`\sqrt[3]{x}`, &latex.Node{Op: "root", A: variable("x"), B: num(3)}},
		{`\sqrt{x}`, &latex.Node{Op: "root", A: variable("x")}},
		{`x_{12}+x_e`, bin("add", variable("x_12"), variable("x_2.718281828459"))},
		{`\operatorname{sin}x`, &latex.Node{Op: "func", Name: "sin", A: variable("x")}},
		{`y=-x`, bin("eq", variable("y"), &latex.Node{Op: "neg", A: variable("x")})},
		{`0{,}5\times2`, bin("mul", num(0.5), num(2))},
		{`|x|\cdot|y|`, bin("mul", &latex.Node{Op: "abs", A: variable("x")}, &latex.Node{Op: "abs", A: variable("y")})},
	}

	for _, c := range cases {
		t.Run(c.latex, func(t *testing.T) {
			e, ok := latex.Parse(c.latex)
			if !ok {
				t.Fatalf("Parse(%q) not ok", c.latex)
			}
			if !latex.Equal(e.Tree, c.tree) {
				t.Errorf("Parse(%q) tree mismatch", c.latex)
			}
		})
	}
}

func TestParseFails(t *testing.T) {
	for _, input := range []string{
		``, `   `, `2(x`, `(x+1]`, `1.2.3x`, `1.x`, `2\cdots x`, `2x^\circ`, `\placeholder{}`,
		`x^2^3`, `x=y=z`, `привіт`, `\`,
		strings.Repeat("(", 61) + "x" + strings.Repeat(")", 61),
		strings.Repeat("x+", 250) + "xx",
	} {
		if _, ok := latex.Parse(input); ok {
			t.Errorf("Parse(%q) ok, want fail", input)
		}
	}
}

func TestBounds(t *testing.T) {
	// Кожна дужка і сам `x` — по рівню parsePrimary: 59 дужок + x = 60.
	if _, ok := latex.Parse(strings.Repeat("(", 59) + "x" + strings.Repeat(")", 59)); !ok {
		t.Error("depth 60 must parse")
	}
	if _, ok := latex.Parse(strings.Repeat("(", 60) + "x" + strings.Repeat(")", 60)); ok {
		t.Error("depth 61 must fail")
	}
	if _, ok := latex.Parse(strings.Repeat("x+", 249) + "xx"); !ok {
		t.Error("500 characters must parse")
	}
}

func TestVariablesAreSorted(t *testing.T) {
	e, ok := latex.Parse(`y+\beta+x_1+a+x`)
	if !ok {
		t.Fatal("not ok")
	}
	if want := []string{"a", "beta", "x", "x_1", "y"}; !slices.Equal(e.Variables, want) {
		t.Errorf("Variables = %v, want %v", e.Variables, want)
	}
}

func TestEvaluate(t *testing.T) {
	cases := []struct {
		latex string
		x     float64
		want  float64
	}{
		{`\sqrt[3]{-8}`, 0, -2},
		{`\frac{1}{x}`, 0, math.Inf(1)},
		{`\sqrt{x}`, -1, math.NaN()},
		{`x^{0.5}`, -4, math.NaN()},
		{`\ln x`, 0, math.NaN()},
		{`\log_{2}8`, 0, 3},
		{`\log_{1}8`, 0, math.NaN()},
		{`2x=4`, 3, 2},
		{`\pi`, 0, math.Pi},
		{`e`, 0, math.E},
		{`y`, 0, math.NaN()},
	}

	for _, c := range cases {
		t.Run(c.latex, func(t *testing.T) {
			e, ok := latex.Parse(c.latex)
			if !ok {
				t.Fatalf("Parse(%q) not ok", c.latex)
			}
			got := e.Evaluate(map[string]float64{"x": c.x})
			if math.IsNaN(c.want) {
				if !math.IsNaN(got) {
					t.Errorf("Evaluate = %v, want NaN", got)
				}

				return
			}
			if math.Abs(got-c.want) > 1e-12 && got != c.want {
				t.Errorf("Evaluate = %v, want %v", got, c.want)
			}
		})
	}
}
