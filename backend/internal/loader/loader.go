package loader

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"GlobantDevicePortal/internal/entities"
)

type SeedData struct {
	Participants []entities.Participant
	DailyRecords []entities.DailyRecord
}

// LoadSeed reads participants.json and daily.json from seedDir and returns normalized slices.
func LoadSeed(seedDir string) (SeedData, error) {
	participantsRaw, err := os.ReadFile(filepath.Join(seedDir, "participants.json"))
	if err != nil {
		return SeedData{}, fmt.Errorf("read participants seed file: %w", err)
	}

	dailyRaw, err := os.ReadFile(filepath.Join(seedDir, "daily.json"))
	if err != nil {
		return SeedData{}, fmt.Errorf("read daily seed file: %w", err)
	}

	var rawParticipants []entities.Participant
	if err := json.Unmarshal(participantsRaw, &rawParticipants); err != nil {
		return SeedData{}, fmt.Errorf("parse participants.json: %w", err)
	}

	var rawDaily []entities.DailyRecord
	if err := json.Unmarshal(dailyRaw, &rawDaily); err != nil {
		return SeedData{}, fmt.Errorf("parse daily.json: %w", err)
	}

	participants := make([]entities.Participant, 0, len(rawParticipants))
	for _, p := range rawParticipants {
		id := strings.TrimSpace(p.ParticipantID)
		if id == "" {
			continue
		}
		p.ParticipantID = id
		participants = append(participants, p)
	}

	dailyRecords := make([]entities.DailyRecord, 0, len(rawDaily))
	for _, d := range rawDaily {
		pid := strings.TrimSpace(d.ParticipantID)
		date := strings.TrimSpace(d.Date)
		if pid == "" || date == "" {
			continue
		}
		d.ParticipantID = pid
		d.Date = date
		dailyRecords = append(dailyRecords, d)
	}

	return SeedData{
		Participants: participants,
		DailyRecords: dailyRecords,
	}, nil
}
