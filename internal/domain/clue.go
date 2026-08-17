package domain

import (
	"math"
	"time"
)

type ViolationType string

const (
	ViolationPoaching           ViolationType = "poaching"             // 盗猎
	ViolationIllegalFelling     ViolationType = "illegal_felling"      // 盗伐
	ViolationCoreAreaEntry      ViolationType = "core_area_entry"      // 违规进入核心区
	ViolationCrossBorderGrazing ViolationType = "cross_border_grazing" // 越界放牧
)

type ClueRole string

const (
	ClueRolePrimary        ClueRole = "primary"
	ClueRoleCoInvestigator ClueRole = "co_investigator"
)

type ClueStatus string

const (
	ClueStatusDiscovered ClueStatus = "discovered"
	ClueStatusRegistered ClueStatus = "registered"
	ClueStatusOverdue    ClueStatus = "overdue"
)

type Clue struct {
	ID            string        `json:"id"`
	CaseFileID    string        `json:"case_file_id"`
	ReporterID    string        `json:"reporter_id"`
	ViolationType ViolationType `json:"violation_type"`
	Description   string        `json:"description"`
	Latitude      float64       `json:"latitude"`
	Longitude     float64       `json:"longitude"`
	DiscoveredAt  time.Time     `json:"discovered_at"`
	RegisteredAt  time.Time     `json:"registered_at"`
	Role          ClueRole      `json:"role"`
	Status        ClueStatus    `json:"status"`
}

type DedupConfig struct {
	LocationThresholdMeters float64
	TimeThreshold           time.Duration
}

var DefaultDedupConfig = DedupConfig{
	LocationThresholdMeters: 500,
	TimeThreshold:           time.Hour,
}

func (c *Clue) Match(other *Clue, cfg DedupConfig) bool {
	if c == nil || other == nil {
		return false
	}
	if c.ViolationType != other.ViolationType {
		return false
	}
	dist := HaversineMeters(c.Latitude, c.Longitude, other.Latitude, other.Longitude)
	if dist > cfg.LocationThresholdMeters {
		return false
	}
	diff := c.DiscoveredAt.Sub(other.DiscoveredAt)
	if diff < 0 {
		diff = -diff
	}
	return diff <= cfg.TimeThreshold
}

func (c *Clue) RegistrationOverdue(now time.Time) bool {
	return now.Sub(c.DiscoveredAt) > 24*time.Hour
}

func HaversineMeters(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371000
	phi1 := lat1 * math.Pi / 180
	phi2 := lat2 * math.Pi / 180
	deltaPhi := (lat2 - lat1) * math.Pi / 180
	deltaLambda := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(deltaPhi/2)*math.Sin(deltaPhi/2) +
		math.Cos(phi1)*math.Cos(phi2)*
			math.Sin(deltaLambda/2)*math.Sin(deltaLambda/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadius * c
}
