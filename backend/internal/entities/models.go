package entities

type Participant struct {
	ParticipantID string  `json:"participantId"`
	DeviceID      *string `json:"deviceId"`
	Site          string  `json:"site"`
	EnrolledOn    string  `json:"enrolledOn"`
}

type DailyRecord struct {
	ParticipantID string  `json:"participantId"`
	Date          string  `json:"date"` // Local calendar date: YYYY-MM-DD
	WearHours     float64 `json:"wearHours"`
	SyncCount     int     `json:"syncCount"`
}
