package seeders

import (
	"context"
	"encoding/json"

	"go.laravel.com/db"

	"app/actions/puzzles"
	"app/models"
)

// Демо-головоломки розділу «Цікаві задачі» (G10). Справжній набір пише адміністратор
// в адмінці; ці — щоб розділ не був порожнім одразу після `db:seed`.
type demoPuzzle struct {
	Title, Statement, Hint, Solution string
	Type                             models.AnswerType
	Spec                             map[string]any
	// Answer — правильна відповідь так, як її шле учень (для демо-розвʼязань).
	Answer     string
	Difficulty int16
}

func numberPuzzle(title, statement, hint, solution, answer string, difficulty int16) demoPuzzle {
	return demoPuzzle{
		Title: title, Statement: statement, Hint: hint, Solution: solution,
		Type: models.AnswerNumber, Spec: map[string]any{"value": answer, "tolerance": 0},
		Answer: `"` + answer + `"`, Difficulty: difficulty,
	}
}

var demoPuzzles = []demoPuzzle{
	numberPuzzle("Сума від 1 до 100", "Знайдіть суму $1 + 2 + 3 + \\dots + 100$.",
		"Складайте числа парами: перше з останнім, друге з передостаннім.",
		"Пар 50, і кожна дає $101$: $50 \\cdot 101 = 5050$.", "5050", 1),
	numberPuzzle("Вік брата", "Андрієві 12 років, і він удвічі старший за брата. Скільки років буде братові, коли Андрієві виповниться 20?",
		"Різниця у віці не змінюється.",
		"Братові зараз 6, різниця — 6 років. Коли Андрієві буде 20, братові — $20 - 6 = 14$.", "14", 1),
	numberPuzzle("Равлик на стовпі", "Равлик лізе на стовп заввишки 10 м. За день він піднімається на 3 м, а за ніч сповзає на 2 м. На який день він добереться до вершини?",
		"Останнього дня равлик уже не сповзає.",
		"За добу равлик піднімається на 1 м, тож на ранок восьмого дня він на висоті 7 м і за день долає останні 3 м. Відповідь: на 8-й день.", "8", 2),
	numberPuzzle("Рукостискання", "Зустрілися 10 друзів, і кожен потиснув руку кожному. Скільки було рукостискань?",
		"Кожне рукостискання рахується для двох людей одразу.",
		"Кожен із 10 тисне руку 9 іншим, але так кожне рукостискання пораховано двічі: $\\frac{10 \\cdot 9}{2} = 45$.", "45", 1),
	numberPuzzle("Кут між стрілками", "Який кут (у градусах) між годинною й хвилинною стрілками о 15:30?",
		"Годинна стрілка о пів на четверту вже не стоїть рівно на трійці.",
		"Хвилинна стрілка на шістці — $180^\\circ$. Годинна пройшла $3{,}5$ поділки по $30^\\circ$ — це $105^\\circ$. Різниця: $75^\\circ$.", "75", 2),
	numberPuzzle("Остання цифра", "Якою цифрою закінчується число $7^{2026}$?",
		"Випишіть останні цифри степенів сімки: вони повторюються.",
		"Останні цифри йдуть по колу: 7, 9, 3, 1. Остача від ділення 2026 на 4 дорівнює 2, тож цифра — друга в колі: 9.", "9", 2),
	{
		Title:     "Фальшива монета",
		Statement: "Є 9 однакових на вигляд монет, одна з них легша за інші. Скількох зважувань на шалькових терезах без гир досить, щоб напевно знайти її?",
		Hint:      "Ділити монети варто не навпіл, а на три купки.",
		Solution:  "Кладемо на шальки по 3 монети: легша купка (або та, що лишилась, якщо терези в рівновазі) містить фальшиву. Друге зважування — дві монети з цієї трійки. Досить 2 зважувань.",
		Type:      models.AnswerChoice, Spec: map[string]any{"options": []string{"1", "2", "3", "4"}, "correct": 1},
		Answer: `1`, Difficulty: 2,
	},
	numberPuzzle("Квадрати на шахівниці", "Скільки всього квадратів (усіх розмірів) можна знайти на шахівниці $8 \\times 8$?",
		"Порахуйте окремо квадрати $1 \\times 1$, $2 \\times 2$ і так далі.",
		"Квадратів зі стороною $k$ є $(9-k)^2$. Разом: $64 + 49 + 36 + 25 + 16 + 9 + 4 + 1 = 204$.", "204", 3),
	{
		Title:     "Прості числа",
		Statement: "Які з цих чисел прості?",
		Hint:      "Перевірте подільність на 3, 7 і 13.",
		Solution:  "$51 = 3 \\cdot 17$, $57 = 3 \\cdot 19$, $91 = 7 \\cdot 13$. Простими лишаються 53 і 59.",
		Type:      models.AnswerMultiChoice, Spec: map[string]any{"options": []string{"51", "53", "57", "59", "91"}, "correct": []int{1, 3}},
		Answer: `[1,3]`, Difficulty: 1,
	},
	numberPuzzle("Потяги назустріч", "Два потяги одночасно виїхали назустріч один одному з міст, між якими 300 км. Швидкість першого — 60 км/год, другого — 90 км/год. Через скільки годин вони зустрінуться?",
		"За годину відстань між потягами зменшується на суму швидкостей.",
		"Потяги зближуються зі швидкістю $60 + 90 = 150$ км/год: $300 : 150 = 2$ години.", "2", 1),
	numberPuzzle("Сума цифр девʼять", "Скільки двоцифрових чисел мають суму цифр 9?",
		"Перша цифра може бути від 1 до 9.",
		"Це 18, 27, 36, 45, 54, 63, 72, 81 і 90 — усього 9 чисел.", "9", 1),
	numberPuzzle("Діагоналі десятикутника", "Скільки діагоналей в опуклого десятикутника?",
		"З однієї вершини діагональ не веде до неї самої й двох сусідніх.",
		"З кожної з 10 вершин виходить 7 діагоналей, і кожну пораховано двічі: $\\frac{10 \\cdot 7}{2} = 35$.", "35", 2),
	numberPuzzle("Трикутник 13, 14, 15", "Сторони трикутника дорівнюють 13, 14 і 15. Знайдіть його площу.",
		"Скористайтеся формулою Герона.",
		"Півпериметр $p = 21$. Площа: $\\sqrt{21 \\cdot 8 \\cdot 7 \\cdot 6} = \\sqrt{7056} = 84$.", "84", 3),
	numberPuzzle("Нулі факторіала", "Скількома нулями закінчується число $100!$?",
		"Кожен нуль — це множник 10, тобто пара 2 і 5. Пʼятірок менше, ніж двійок.",
		"Чисел, кратних 5, до 100 є 20, а кратних 25 — ще 4 (вони дають по другій пʼятірці). Разом $20 + 4 = 24$ нулі.", "24", 3),
	numberPuzzle("Сторінки книжки", "Щоб пронумерувати сторінки книжки, знадобилося 189 цифр. Скільки в книжці сторінок?",
		"На сторінки 1–9 іде по одній цифрі, далі — по дві.",
		"На сторінки 1–9 пішло 9 цифр. Лишилось $189 - 9 = 180$ цифр — це 90 двоцифрових номерів. Разом $9 + 90 = 99$ сторінок.", "99", 2),
}

// Скільки перших головоломок розвʼязав кожен демо-учень: рейтинг курсу не порожній.
var demoSolvers = []struct {
	Email string
	Count int
}{
	{"student1@klitynka.test", 7},
	{"student2@klitynka.test", 4},
	{"student3@klitynka.test", 1},
}

// seedDemoPuzzles створює й публікує головоломки тими самими діями, що й адмінка, і
// додає демо-розвʼязання. Пропускає головоломку з такою самою назвою; розвʼязань не
// додає учневі, який уже щось розвʼязав.
func seedDemoPuzzles(ctx context.Context, admin models.User, students []models.User) error {
	existing, err := db.Table("puzzles").Pluck[string](ctx, "title")
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for _, title := range existing {
		have[title] = true
	}

	created := []models.Puzzle{}
	for _, p := range demoPuzzles {
		if have[p.Title] {
			continue
		}
		puzzle, err := puzzles.Create(ctx, admin.ID, puzzles.Fields{
			Title: p.Title, Statement: p.Statement, Hint: &p.Hint, Solution: &p.Solution,
			AnswerType: p.Type, AnswerSpec: specOf(p.Spec), Difficulty: p.Difficulty,
		})
		if err != nil {
			return err
		}
		if err := puzzles.SetStatus(ctx, &puzzle, models.PuzzlePublished); err != nil {
			return err
		}
		created = append(created, puzzle)
	}
	// Розвʼязання — лише для щойно створеного повного набору.
	if len(created) != len(demoPuzzles) {
		return nil
	}

	for _, solver := range demoSolvers {
		for _, student := range students {
			if student.Email != solver.Email {
				continue
			}
			for i := 0; i < solver.Count && i < len(created); i++ {
				if _, err := puzzles.Submit(ctx, student.ID, &created[i], json.RawMessage(demoPuzzles[i].Answer)); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// specOf — answer_spec так, як він приходить із форми (JSON → any).
func specOf(spec map[string]any) any {
	encoded, _ := json.Marshal(spec)
	var decoded any
	_ = json.Unmarshal(encoded, &decoded)

	return decoded
}
