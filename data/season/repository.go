package season

import (
	"fmt"

	"github.com/google/uuid"
)

type Season struct {
	ID     uuid.UUID
	Number int
}

func (s Season) String() string {
	return fmt.Sprintf("Season %d", s.Number)
}

type Team struct {
	ID       uuid.UUID
	SeasonID uuid.UUID
	PartnerA string
	PartnerB string
}

func (t Team) String() string {
	return fmt.Sprintf("%s and %s", t.PartnerA, t.PartnerB)
}

type TableTeam struct {
	Team
	RankAverage  float64
	PlaceAverage float64
	ScoreTotal   float64
}

type TablePlacement struct {
	Placement
	WeightedPlace int
}

type Leg struct {
	ID        uuid.UUID
	SeasonID  uuid.UUID
	Number    int
	Locale    string
	Finalized bool
}

func (l Leg) String() string {
	return fmt.Sprintf("Leg %d: %s", l.Number, l.Locale)
}

type FullLeg struct {
	Leg,
	Placements []Placement
}

type Placement struct {
	ID         uuid.UUID
	LegID      uuid.UUID
	TeamID     uuid.UUID
	Place      int
	Winner     bool
	Eliminated bool
}

type ListedPlacement struct {
	ID         uuid.UUID
	Team       Team
	Place      int
	Eliminated bool
}

func (p ListedPlacement) String() string {
	if p.Eliminated {
		return fmt.Sprintf("%d) %s - Eliminated", p.Place, p.Team)
	}
	return fmt.Sprintf("%d) %s", p.Place, p.Team)
}

type SeasonPlayer struct {
	PlayerID   uuid.UUID
	PlayerName string

	Total float64

	Legs []SeasonPlayerLeg
}

type SeasonPlayerLeg struct {
	LegID     uuid.UUID
	LegNumber int

	Score float64
}

type PerspectiveSeason struct {
	Season
	ViewOnly bool
	Teams    []TableTeam
	Legs     []PerspectiveLeg
}

type PerspectiveLeg struct {
	Leg
	Finalized         bool
	RankingsFinalized bool
	Revealed          bool
	Placements        map[uuid.UUID]TablePlacement
	Rankings          map[uuid.UUID]Rank
}
