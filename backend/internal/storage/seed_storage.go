package storage

import (
	"GlobantDevicePortal/internal/loader"
	"strings"

	"GlobantDevicePortal/internal/entities"
)

type SeedStore struct {
	participantsByID          map[string]entities.Participant
	dailyByParticipantAndDate map[string]map[string]entities.DailyRecord
}

func NewSeedStore(data loader.SeedData) Repository {
	participantsByID := make(map[string]entities.Participant, len(data.Participants))
	for _, p := range data.Participants {
		id := strings.TrimSpace(p.ParticipantID)
		if id == "" {
			continue
		}
		p.ParticipantID = id
		participantsByID[id] = p
	}

	dailyByParticipantAndDate := make(map[string]map[string]entities.DailyRecord)
	for _, d := range data.DailyRecords {
		pid := strings.TrimSpace(d.ParticipantID)
		date := strings.TrimSpace(d.Date)
		if pid == "" || date == "" {
			continue
		}
		d.ParticipantID = pid
		d.Date = date

		if _, ok := dailyByParticipantAndDate[pid]; !ok {
			dailyByParticipantAndDate[pid] = make(map[string]entities.DailyRecord)
		}
		dailyByParticipantAndDate[pid][date] = d
	}

	return &SeedStore{
		participantsByID:          participantsByID,
		dailyByParticipantAndDate: dailyByParticipantAndDate,
	}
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
