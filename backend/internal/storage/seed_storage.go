package storage

import (
	"strings"

	"GlobantDevicePortal/internal/entities"
)

type SeedStore struct {
	participantsByID          map[string]entities.Participant
	dailyByParticipantAndDate map[string]map[string]entities.DailyRecord
}

func (s *SeedStore) GetParticipant(id string) (entities.Participant, bool) {
	p, ok := s.participantsByID[strings.TrimSpace(id)]
	return p, ok
}

func (s *SeedStore) GetDailyRecord(participantID, date string) (entities.DailyRecord, bool) {
	byDate, ok := s.dailyByParticipantAndDate[strings.TrimSpace(participantID)]
	if !ok {
		return entities.DailyRecord{}, false
	}
	rec, ok := byDate[strings.TrimSpace(date)]
	return rec, ok
}
