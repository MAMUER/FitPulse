// Пакет entity определяет основные доменные сущности.
package entity

import "time"

type MealSlot struct {
	ID        string
	UserID    string
	SlotName  string
	SlotTime  *time.Time
	IsActive  bool
	SortOrder int
	CreatedAt time.Time
}

type MealEntry struct {
	ID           string
	UserID       string
	MealSlotID   string
	DishID       int
	Date         string
	PortionGrams int
	EatenAt      *time.Time
	CreatedAt    time.Time
}

type Dish struct {
	ID             int
	OwnerUserID    string
	Name           string
	MealSlot       string
	CaloriesPer100 int
	ProteinG       int
	FatG           int
	CarbG          int
	WaterContentG  int
	IconURL        string
	CreatedAt      time.Time
}

type WaterIntake struct {
	ID        string
	UserID    string
	Glasses   int
	Date      string
	CreatedAt time.Time
}

type DailyWaterGoal struct {
	UserID         string
	GlassesPerDay  int
	UpdatedAt      time.Time
}
