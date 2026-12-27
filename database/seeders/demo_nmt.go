package seeders

import (
	"context"
	_ "embed"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions/nmt"
	"app/actions/problems"
	"app/models"
)

// Демо-дані «Підготовки до НМТ» (G14): теми, повний тест у форматі іспиту й два
// тематичні. Задачі власні, не з офіційних тестів; шкала й коефіцієнти — офіційні, 2026 року.

const demoNmtYear = 2026

// Коефіцієнти 2026 року — справжні, з додатка 10 (і переліку додатка 9) Порядку прийому:
// той самий файл адміністратор вставляє в адмінку на робочому сайті.
//
//go:embed nmt/coefficients-2026.txt
var nmtCoefficients2026 string

// Шкала з математики 2026 року — додаток 5 того самого Порядку.
//
//go:embed nmt/scale-2026.txt
var nmtScale2026 string

const (
	nmtScaleSource        = "Порядок прийому 2026, наказ МОН від 26.02.2026 № 373, додаток 5"
	nmtCoefficientsSource = "Порядок прийому 2026, наказ МОН від 26.02.2026 № 373, додатки 9 і 10"
	nmtSupportFactor2026  = 1.02
)

// Теми демо-набору; остаточний перелік веде адміністратор.
const (
	topicNumbers     = "Числа і вирази"
	topicEquations   = "Рівняння і нерівності"
	topicFunctions   = "Функції"
	topicChance      = "Комбінаторика і ймовірність"
	topicPlane       = "Планіметрія"
	topicSolids      = "Стереометрія"
	topicCoordinates = "Координати і вектори"
)

var demoNmtTopics = []struct {
	Section models.NmtSection
	Names   []string
}{
	{models.NmtAlgebra, []string{topicNumbers, topicEquations, topicFunctions, topicChance}},
	{models.NmtGeometry, []string{topicPlane, topicSolids, topicCoordinates}},
}

type demoNmtProblem struct {
	Title, Statement, Solution, Topic string
	Type                              models.AnswerType
	Spec                              map[string]any
	Points                            int16
}

func nmtChoice(topic, title, statement, solution string, correct int, options ...string) demoNmtProblem {
	return demoNmtProblem{title, statement, solution, topic, models.AnswerChoice, map[string]any{"options": options, "correct": correct}, 1}
}

func nmtMatching(topic, title, statement, solution string, rows, options []string, correct []int) demoNmtProblem {
	return demoNmtProblem{title, statement, solution, topic, models.AnswerMatching, map[string]any{"rows": rows, "options": options, "correct": correct}, 3}
}

func nmtShort(topic, title, statement, solution, answer string) demoNmtProblem {
	return demoNmtProblem{title, statement, solution, topic, models.AnswerNumber, map[string]any{"value": answer, "tolerance": 0}, 2}
}

// 15 завдань на вибір, 3 на відповідність і 4 з короткою відповіддю: 15 + 9 + 8 = 32 бали.
var demoNmtProblems = []demoNmtProblem{
	nmtChoice(topicNumbers, "Добуток степенів", "Обчисліть $2^3 \\cdot 2^{-1}$.",
		"$2^{3-1} = 2^2 = 4$.", 1, "$2$", "$4$", "$8$", "$16$", "$\\frac{1}{2}$"),
	nmtChoice(topicNumbers, "Відсоток від числа", "Знайдіть $15\\%$ від числа $240$.",
		"$240 \\cdot 0{,}15 = 36$.", 2, "$24$", "$30$", "$36$", "$40$", "$45$"),
	nmtChoice(topicNumbers, "Різниця коренів", "Спростіть вираз $\\sqrt{50} - \\sqrt{8}$.",
		"$5\\sqrt{2} - 2\\sqrt{2} = 3\\sqrt{2}$.", 1, "$\\sqrt{42}$", "$3\\sqrt{2}$", "$7\\sqrt{2}$", "$3$", "$21\\sqrt{2}$"),
	nmtChoice(topicEquations, "Лінійне рівняння", "Розвʼяжіть рівняння $3x - 7 = 11$.",
		"$3x = 18$, тож $x = 6$.", 2, "$\\frac{4}{3}$", "$4$", "$6$", "$12$", "$18$"),
	nmtChoice(topicEquations, "Сума коренів", "Знайдіть суму коренів рівняння $x^2 - 5x + 6 = 0$.",
		"За теоремою Вієта сума коренів дорівнює $5$ (корені $2$ і $3$).", 3, "$-6$", "$-5$", "$1$", "$5$", "$6$"),
	nmtChoice(topicEquations, "Лінійна нерівність", "Розвʼяжіть нерівність $2x + 1 > 7$.",
		"$2x > 6$, тож $x > 3$.", 1, "$(-\\infty; 3)$", "$(3; +\\infty)$", "$[3; +\\infty)$", "$(4; +\\infty)$", "$(-3; +\\infty)$"),
	nmtChoice(topicNumbers, "Логарифм", "Обчисліть $\\log_2 32$.",
		"$2^5 = 32$, тож $\\log_2 32 = 5$.", 1, "$4$", "$5$", "$6$", "$16$", "$64$"),
	nmtChoice(topicNumbers, "Синус і косинус", "Обчисліть $\\sin 30^\\circ + \\cos 60^\\circ$.",
		"$\\frac{1}{2} + \\frac{1}{2} = 1$.", 2, "$0$", "$\\frac{1}{2}$", "$1$", "$\\sqrt{3}$", "$2$"),
	nmtChoice(topicFunctions, "Область визначення", "Знайдіть область визначення функції $y = \\sqrt{x - 4}$.",
		"Підкореневий вираз невідʼємний: $x \\ge 4$.", 2, "$(-\\infty; 4]$", "$(4; +\\infty)$", "$[4; +\\infty)$", "$[-4; +\\infty)$", "$[0; +\\infty)$"),
	nmtChoice(topicFunctions, "Похідна многочлена", "Знайдіть похідну функції $f(x) = x^3 - 2x$.",
		"$(x^3)' = 3x^2$, $(2x)' = 2$.", 1, "$x^2 - 2$", "$3x^2 - 2$", "$3x^2 - 2x$", "$3x^2$", "$\\frac{x^4}{4} - x^2$"),
	nmtChoice(topicChance, "Біла кулька", "У коробці 3 білі й 7 чорних кульок. Навмання беруть одну. Яка ймовірність, що вона біла?",
		"Сприятливих випадків 3 із 10.", 1, "$\\frac{3}{7}$", "$0{,}3$", "$0{,}7$", "$\\frac{1}{3}$", "$0{,}1$"),
	nmtChoice(topicPlane, "Третій кут", "Два кути трикутника дорівнюють $50^\\circ$ і $60^\\circ$. Знайдіть третій кут.",
		"$180^\\circ - 50^\\circ - 60^\\circ = 70^\\circ$.", 1, "$60^\\circ$", "$70^\\circ$", "$80^\\circ$", "$110^\\circ$", "$120^\\circ$"),
	nmtChoice(topicPlane, "Гіпотенуза", "Катети прямокутного трикутника дорівнюють $6$ см і $8$ см. Знайдіть гіпотенузу.",
		"$\\sqrt{36 + 64} = 10$ см.", 1, "$7$ см", "$10$ см", "$12$ см", "$14$ см", "$48$ см"),
	nmtChoice(topicSolids, "Обʼєм куба", "Ребро куба дорівнює $3$ см. Знайдіть його обʼєм.",
		"$3^3 = 27$ см³.", 2, "$9$ см³", "$18$ см³", "$27$ см³", "$36$ см³", "$54$ см³"),
	nmtChoice(topicCoordinates, "Середина відрізка", "Знайдіть координати середини відрізка з кінцями $A(2; -3)$ і $B(6; 5)$.",
		"$\\left(\\frac{2 + 6}{2}; \\frac{-3 + 5}{2}\\right) = (4; 1)$.", 0, "$(4; 1)$", "$(8; 2)$", "$(2; 4)$", "$(4; 4)$", "$(-2; -4)$"),
	nmtMatching(topicNumbers, "Значення виразів", "Установіть відповідність між виразом і його значенням.",
		"$3^{-2} = \\frac{1}{9}$; $\\sqrt[3]{27} = 3$; $3^0 = 1$.",
		[]string{"$3^{-2}$", "$\\sqrt[3]{27}$", "$3^0$"},
		[]string{"$1$", "$3$", "$9$", "$\\frac{1}{9}$", "$-9$"}, []int{3, 1, 0}),
	nmtMatching(topicFunctions, "Властивості функцій", "Установіть відповідність між функцією та її властивістю.",
		"$y = x^2 + 1$ парна; $y = -2x$ спадає; $\\log_3 3 = 1$, тож графік проходить через $(3; 1)$.",
		[]string{"$y = x^2 + 1$", "$y = -2x$", "$y = \\log_3 x$"},
		[]string{"спадає на всій області визначення", "є парною", "графік проходить через точку $(3; 1)$", "є періодичною", "графік проходить через точку $(0; -1)$"},
		[]int{1, 0, 2}),
	nmtMatching(topicPlane, "Площі фігур", "Установіть відповідність між фігурою та її площею.",
		"Квадрат: $\\frac{4^2}{2} = 8$; прямокутник: $3 \\cdot 5 = 15$; ромб: $\\frac{6 \\cdot 8}{2} = 24$.",
		[]string{"квадрат із діагоналлю $4$", "прямокутник зі сторонами $3$ і $5$", "ромб із діагоналями $6$ і $8$"},
		[]string{"$8$", "$15$", "$16$", "$24$", "$48$"}, []int{0, 1, 3}),
	nmtShort(topicEquations, "Ірраціональне рівняння", "Розвʼяжіть рівняння $\\sqrt{2x + 3} = 5$.",
		"$2x + 3 = 25$, тож $x = 11$.", "11"),
	nmtShort(topicFunctions, "Член прогресії", "Перший член арифметичної прогресії дорівнює $4$, а різниця — $3$. Знайдіть двадцятий член.",
		"$4 + 19 \\cdot 3 = 61$.", "61"),
	nmtShort(topicChance, "Трицифрові числа", "Скільки різних трицифрових чисел можна скласти з цифр $1$, $2$, $3$, $4$, $5$, якщо цифри в числі не повторюються?",
		"$5 \\cdot 4 \\cdot 3 = 60$.", "60"),
	nmtShort(topicSolids, "Обʼєм піраміди", "Сторона основи правильної чотирикутної піраміди дорівнює $6$ см, а висота — $4$ см. Знайдіть обʼєм піраміди (у см³).",
		"$\\frac{1}{3} \\cdot 6^2 \\cdot 4 = 48$ см³.", "48"),
}

const demoNmtTitle = "Демонстраційний тест НМТ"

// seedDemoNmt створює набір тими самими діями, що й адмінка. Задачу чи тест із такою
// назвою пропускає, тож повторний запуск нічого не дублює.
func seedDemoNmt(ctx context.Context, admin models.User) error {
	topicIDs, err := seedDemoNmtTopics(ctx)
	if err != nil {
		return err
	}

	all := []nmt.Item{}
	byTopic := map[string][]nmt.Item{}
	total := 0
	for _, p := range demoNmtProblems {
		subject := models.SubjectAlgebra
		if p.Topic == topicPlane || p.Topic == topicSolids || p.Topic == topicCoordinates {
			subject = models.SubjectGeometry
		}
		problem, err := model.Query[models.Problem]().WhereEq("owner_id", admin.ID).WhereEq("title", p.Title).First(ctx)
		if db.IsNotFound(err) {
			problem, err = problems.Create(ctx, admin.ID, problems.Fields{
				Title: &p.Title, Subject: subject, Statement: p.Statement, Solution: &p.Solution,
				AnswerType: p.Type, AnswerSpec: specOf(p.Spec), DefaultPoints: p.Points, Tags: []string{"НМТ"},
			})
		}
		if err != nil {
			return err
		}
		item := nmt.Item{ProblemID: problem.ID, Points: p.Points, TopicID: new(topicIDs[p.Topic])}
		all = append(all, item)
		byTopic[p.Topic] = append(byTopic[p.Topic], item)
		total += int(p.Points)
	}

	// Навчальну шкалу зі старих демо-даних замінюємо офіційною, внесену людиною — не чіпаємо.
	hasScale, err := db.Table("nmt_scales").WhereEq("year", demoNmtYear).WhereEq("is_demo", false).Exists(ctx)
	if err != nil {
		return err
	}
	if !hasScale {
		points, err := nmt.ParseScale(nmtScale2026)
		if err != nil {
			return err
		}
		if err := nmt.SaveScale(ctx, demoNmtYear, new(nmtScaleSource), false, points); err != nil {
			return err
		}
	}

	// Якщо максимум внесеної шкали інший, повний тест лишиться прихованим.
	scale, err := model.Query[models.NmtScale]().WhereEq("year", demoNmtYear).First(ctx)
	if err != nil {
		return err
	}
	if err := seedDemoNmtTest(ctx, admin.ID, nmt.Fields{
		Title: demoNmtTitle, Year: demoNmtYear, Kind: models.NmtFull, DurationMinutes: 60,
	}, all, nmt.MaxScore(scale.Points.V) == total); err != nil {
		return err
	}
	for _, topic := range []string{topicEquations, topicPlane} {
		if err := seedDemoNmtTest(ctx, admin.ID, nmt.Fields{
			Title: topic + ": короткий тест", Year: demoNmtYear, Kind: models.NmtByTopic,
			TopicID: new(topicIDs[topic]), DurationMinutes: 15,
		}, byTopic[topic], true); err != nil {
			return err
		}
	}

	return seedNmtCoefficients(ctx)
}

func seedNmtCoefficients(ctx context.Context) error {
	exists, err := db.Table("nmt_coefficients").WhereEq("year", demoNmtYear).Exists(ctx)
	if err != nil || exists {
		return err
	}
	specialties, err := nmt.ParseSpecialties(nmtCoefficients2026)
	if err != nil {
		return err
	}

	return nmt.SaveCoefficients(ctx, demoNmtYear, nmtCoefficientsSource, models.NmtCoefficientData{
		SupportFactor: nmtSupportFactor2026, Specialties: specialties,
	})
}

func seedDemoNmtTopics(ctx context.Context) (map[string]int64, error) {
	ids := map[string]int64{}
	for _, section := range demoNmtTopics {
		for i, name := range section.Names {
			topic, err := model.Query[models.NmtTopic]().WhereEq("section", section.Section).WhereEq("name", name).First(ctx)
			if db.IsNotFound(err) {
				topic = models.NmtTopic{Name: name, Section: section.Section, Position: int16(i + 1)}
				err = model.Create(ctx, &topic)
			}
			if err != nil {
				return nil, err
			}
			ids[name] = topic.ID
		}
	}

	return ids, nil
}

func seedDemoNmtTest(ctx context.Context, adminID int64, fields nmt.Fields, items []nmt.Item, publish bool) error {
	exists, err := db.Table("nmt_tests").WhereEq("title", fields.Title).Exists(ctx)
	if err != nil || exists {
		return err
	}
	test, err := nmt.Create(ctx, adminID, fields)
	if err != nil {
		return err
	}
	if err := nmt.SetProblems(ctx, &test, adminID, items); err != nil || !publish {
		return err
	}

	return nmt.SetPublished(ctx, &test, true)
}
