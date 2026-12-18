// Порт рядок у рядок обчислювальної частини PHP-класу
// App\Support\Math\LatexExpression (evaluate, evaluateNode, power, root, apply).
package latex

import "math"

// Evaluate — значення виразу; для рівності — різниця лівої й правої частин.
// Поза областю визначення (ділення на нуль, корінь із відʼємного) — NaN.
func (e *Expression) Evaluate(values map[string]float64) float64 {
	if e.IsEquation() {
		return evaluateNode(e.Tree.A, values) - evaluateNode(e.Tree.B, values)
	}

	return evaluateNode(e.Tree, values)
}

func evaluateNode(node *Node, values map[string]float64) float64 {
	value := func(child *Node) float64 { return evaluateNode(child, values) }

	switch node.Op {
	case "num":
		return node.Value
	case "var":
		if v, ok := values[node.Name]; ok {
			return v
		}

		return math.NaN()
	case "neg":
		return -value(node.A)
	case "add":
		return value(node.A) + value(node.B)
	case "sub":
		return value(node.A) - value(node.B)
	case "mul":
		return value(node.A) * value(node.B)
	case "div":
		// fdiv: ділення за IEEE 754 — ±INF чи NAN замість винятку.
		return value(node.A) / value(node.B)
	case "pow":
		return power(value(node.A), value(node.B))
	case "abs":
		return math.Abs(value(node.A))
	case "root":
		index := 2.0
		if node.B != nil {
			index = value(node.B)
		}

		return root(value(node.A), index)
	case "func":
		var base *float64
		x := value(node.A)
		if node.B != nil {
			b := value(node.B)
			base = &b
		}

		return apply(node.Name, x, base)
	}

	return math.NaN()
}

func power(base, exponent float64) float64 {
	// Відʼємне число в дробовому степені — поза дійсними числами.
	if base < 0 && math.Floor(exponent) != exponent {
		return math.NaN()
	}

	return math.Pow(base, exponent)
}

func root(value, index float64) float64 {
	if index == 0.0 || math.Floor(index) != index {
		return math.NaN()
	}

	if value < 0 {
		// Корінь непарного степеня з відʼємного існує: ∛(−8) = −2.
		if math.Mod(index, 2.0) != 0.0 {
			return -math.Pow(math.Abs(value), 1/index)
		}

		return math.NaN()
	}

	return math.Pow(value, 1/index)
}

func apply(name string, x float64, base *float64) float64 {
	switch name {
	case "sin":
		return math.Sin(x)
	case "cos":
		return math.Cos(x)
	case "tan", "tg":
		return math.Tan(x)
	case "cot", "ctg":
		return 1.0 / math.Tan(x)
	case "sec":
		return 1.0 / math.Cos(x)
	case "csc":
		return 1.0 / math.Sin(x)
	case "arcsin":
		return math.Asin(x)
	case "arccos":
		return math.Acos(x)
	case "arctan", "arctg":
		return math.Atan(x)
	case "ln":
		if x > 0 {
			return math.Log(x)
		}

		return math.NaN()
	case "lg":
		if x > 0 {
			return math.Log10(x)
		}

		return math.NaN()
	case "log":
		if !(x > 0) {
			return math.NaN()
		}
		if base == nil {
			return math.Log10(x)
		}
		if *base > 0 && *base != 1.0 {
			return phpLog(x, *base)
		}

		return math.NaN()
	case "exp":
		return math.Exp(x)
	}

	return math.NaN()
}

// phpLog — PHP log($x, $base): основи 2 і 10 рахуються через log2/log10,
// решта — ln x / ln base.
func phpLog(x, base float64) float64 {
	switch base {
	case 2.0:
		return math.Log2(x)
	case 10.0:
		return math.Log10(x)
	}

	return math.Log(x) / math.Log(base)
}
