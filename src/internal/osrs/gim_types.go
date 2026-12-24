package osrs

type GroupMode string

const (
	GroupModeGroupIronman         GroupMode = "GROUP_IRONMAN"
	GroupModeHardcoreGroupIronman GroupMode = "HARDCORE_GROUP_IRONMAN"
)

func (m GroupMode) hiscoreInstance() string {
	if m == GroupModeHardcoreGroupIronman {
		return "m=hiscore_oldschool_hardcore_ironman"
	}

	return "m=hiscore_oldschool_ironman"
}

type GroupRankingRow struct {
	GroupId         string
	Rank            int
	Name            string
	Prestiged       bool
	TotalLevel      int
	TotalExperience int64
}

type GroupRankingPage struct {
	Rows     []GroupRankingRow
	LastPage int
}

type GroupStanding struct {
	Rank       int
	Neighbours []GroupRankingRow
}

type GroupMember struct {
	RunescapeName string
	Level         int
	Experience    int64
}

type GroupSkill struct {
	Name       string
	Level      int
	Experience int64
}

type GroupDetail struct {
	GroupId         string
	Name            string
	Size            int
	TotalLevel      int
	TotalExperience int64
	Members         []GroupMember
	Skills          []GroupSkill
}

func (d GroupDetail) ranksAbove(row GroupRankingRow) bool {
	if d.TotalLevel != row.TotalLevel {
		return d.TotalLevel > row.TotalLevel
	}

	return d.TotalExperience > row.TotalExperience
}

func (d GroupDetail) ranksBelow(row GroupRankingRow) bool {
	if d.TotalLevel != row.TotalLevel {
		return d.TotalLevel < row.TotalLevel
	}

	return d.TotalExperience < row.TotalExperience
}
