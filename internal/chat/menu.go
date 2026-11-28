// Пакет chat реализует меню, FAQ и персонализацию.
package chat

import (
	"fmt"
	"strings"
)

type Meal struct {
	Name        string `json:"name"`
	Time        string `json:"time"`
	ProteinG    int    `json:"protein_g"`
	CarbsG      int    `json:"carbs_g"`
	FatG        int    `json:"fat_g"`
	Kcal        int    `json:"kcal"`
	Description string `json:"description"`
}

type DayMenu struct {
	Goal      string `json:"goal"`
	GoalLabel string `json:"goal_label"`
	TotalKcal int    `json:"total_kcal"`
	ProteinG  int    `json:"protein_g"`
	CarbsG    int    `json:"carbs_g"`
	FatG      int    `json:"fat_g"`
	WaterMl   int    `json:"water_ml"`
	Meals     []Meal `json:"meals"`
	Note      string `json:"note"`
}

func kcal(protein, carbs, fat int) int {
	return protein*4 + carbs*4 + fat*9
}

func meal(name, time, description string, protein, carbs, fat int) Meal {
	return Meal{
		Name:        name,
		Time:        time,
		ProteinG:    protein,
		CarbsG:      carbs,
		FatG:        fat,
		Kcal:        kcal(protein, carbs, fat),
		Description: description,
	}
}

const (
	mealBreakfast = "Завтрак"
	mealLunch     = "Обед"
	mealSnack     = "Перекус"
	mealDinner    = "Ужин"
)

type menuTemplate struct {
	label     string
	waterMl   int
	note      string
	breakfast Meal
	lunch     Meal
	snack     Meal
	dinner    Meal
}

var menuTemplates = map[string]menuTemplate{
	"weight_loss": {
		label:     "Снижение веса",
		waterMl:   2000,
		note:      "Лёгкий дефицит калорий, упор на белок и клетчатку. Не является медицинским советом — при заболеваниях или травмах проконсультируйтесь с врачом.",
		breakfast: meal(mealBreakfast, "08:00", "Овсянка на воде с ягодами и горстью орехов", 15, 40, 10),
		lunch:     meal(mealLunch, "13:00", "Куриная грудка-гриль с гречкой и тушёными овощами", 40, 35, 12),
		snack:     meal(mealSnack, "16:30", "Греческий йогурт с яблоком", 10, 18, 3),
		dinner:    meal(mealDinner, "19:30", "Запечённый лосось с брокколи", 35, 12, 18),
	},
	"muscle_gain": {
		label:     "Набор мышечной массы",
		waterMl:   2500,
		note:      "Профицит калорий с высоким содержанием белка для роста мышц. Не является медицинским советом — при заболеваниях или травмах проконсультируйтесь с врачом.",
		breakfast: meal(mealBreakfast, "08:00", "Омлет из 3 яиц с тостом из цельнозернового хлеба и авокадо", 30, 60, 18),
		lunch:     meal(mealLunch, "13:00", "Говядина с рисом и овощами", 50, 70, 20),
		snack:     meal(mealSnack, "16:30", "Творог с бананом и мёдом", 25, 40, 10),
		dinner:    meal(mealDinner, "19:30", "Индейка с пастой из твёрдых сортов и салатом", 45, 55, 18),
	},
	"balance": {
		label:     "Сбалансированное питание",
		waterMl:   2200,
		note:      "Сбалансированный рацион без крайностей. Не является медицинским советом — при заболеваниях или травмах проконсультируйтесь с врачом.",
		breakfast: meal(mealBreakfast, "08:00", "Каша с фруктами, орехами и ложкой мёда", 20, 50, 14),
		lunch:     meal(mealLunch, "13:00", "Булгур с курицей, запечёнными овощами и зеленью", 40, 50, 16),
		snack:     meal(mealSnack, "16:30", "Яблоко и горсть миндаля", 12, 25, 6),
		dinner:    meal(mealDinner, "19:30", "Треска с киноа и салатом из свежих овощей", 38, 30, 18),
	},
	"light_dinner": {
		label:     "Лёгкий ужин",
		waterMl:   2200,
		note:      "Дневной рацион с заменой ужина на лёгкий вариант. Не является медицинским советом — при заболеваниях или травмах проконсультируйтесь с врачом.",
		breakfast: meal(mealBreakfast, "08:00", "Каша с фруктами, орехами и ложкой мёда", 20, 50, 14),
		lunch:     meal(mealLunch, "13:00", "Булгур с курицей, запечёнными овощами и зеленью", 40, 55, 16),
		snack:     meal(mealSnack, "16:30", "Яблоко и горсть миндаля", 12, 20, 5),
		dinner:    meal(mealDinner+" (лёгкий)", "19:00", "Овощной салат с тунцом и оливковым маслом", 25, 15, 8),
	},
}

func IsMenuRequest(question string) bool {
	q := strings.ToLower(question)
	menuWords := []string{
		"меню", "рацион", "питание", "план питания", "составь меню",
		"завтрак", "обед", "ужин", "перекус", "еда", "еду", "поесть",
		"meal", "menu", "diet", "breakfast", "lunch", "dinner",
	}
	for _, w := range menuWords {
		if strings.Contains(q, w) {
			return true
		}
	}
	return false
}

var goalKeywords = []struct {
	goal     string
	keywords []string
}{
	{"light_dinner", []string{"ужен", "легк", "лёг", "dinner", "light"}},
	{"weight_loss", []string{"похуд", "сброс", "сбросить", "вес", "дефиц", "cut", "weight"}},
	{"muscle_gain", []string{"мышц", "масс", "набор", "протеин", "белок", "bulk", "muscle"}},
}

func DetectGoal(question string) string {
	q := strings.ToLower(question)
	for _, entry := range goalKeywords {
		for _, kw := range entry.keywords {
			if strings.Contains(q, kw) {
				return entry.goal
			}
		}
	}
	return "balance"
}

func BuildDayMenu(goal string) DayMenu {
	tmpl, ok := menuTemplates[goal]
	if !ok {
		tmpl = menuTemplates["balance"]
		goal = "balance"
	}
	meals := []Meal{tmpl.breakfast, tmpl.lunch, tmpl.snack, tmpl.dinner}

	var totalKcal, totalP, totalC, totalF int
	for _, m := range meals {
		totalKcal += m.Kcal
		totalP += m.ProteinG
		totalC += m.CarbsG
		totalF += m.FatG
	}

	return DayMenu{
		Goal:      goal,
		GoalLabel: tmpl.label,
		TotalKcal: totalKcal,
		ProteinG:  totalP,
		CarbsG:    totalC,
		FatG:      totalF,
		WaterMl:   tmpl.waterMl,
		Meals:     meals,
		Note:      tmpl.note,
	}
}

func MenuSummary(menu DayMenu) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Составил меню на сегодня (%s, ~%d ккал).", menu.GoalLabel, menu.TotalKcal)
	for _, m := range menu.Meals {
		fmt.Fprintf(
			&b, "\n• %s (%s): %s — %d ккал (Б%d Ж%d У%d).",
			m.Name, m.Time, m.Description, m.Kcal,
			m.ProteinG, m.FatG, m.CarbsG,
		)
	}
	fmt.Fprintf(&b, "\nВода: ~%.1f л. %s", float64(menu.WaterMl)/1000.0, menu.Note)
	return b.String()
}

func Respond(question string) (answer string, menu *DayMenu) {
	return RespondWithProfile(question, DietProfile{})
}
