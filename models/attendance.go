package models

type Attendance struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	Date   string `json:"date"`
	Time   string `json:"time"`
	Status string `json:"status"`
}

var Attendances = []Attendance{
	{ID: "1", UserID: "1", Date: "2023-01-01", Time: "09:00", Status: "IN"},
	{ID: "2", UserID: "1", Date: "2023-01-01", Time: "17:00", Status: "OUT"},
}
