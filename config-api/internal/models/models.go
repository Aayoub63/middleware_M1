package models

type Agenda struct {
	ID      string `json:"id" gorm:"primaryKey"`
	Name    string `json:"name"`
	Group   string `json:"group"`
	UCAID   string `json:"uca_id"`
	Enabled bool   `json:"enabled"`
}

type Alert struct {
	ID       string `json:"id" gorm:"primaryKey"`
	Email    string `json:"email"`
	AgendaID string `json:"agenda_id"`
	Type     string `json:"type"` // "all", "room_change", "new_course", "time_change", etc.
	Enabled  bool   `json:"enabled"`
}
