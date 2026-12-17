package storage

import (
	"GlobantDevicePortal/internal/entities"
)

type Repository interface {
	GetParticipant(id string) (entities.Participant, bool)
	GetDailyRecord(participantID, date string) (entities.DailyRecord, bool)
}
