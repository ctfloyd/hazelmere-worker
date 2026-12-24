package osrs

import (
	"errors"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var ErrGroupNotFound = errors.New("group not found on the hiscores")

var ErrParse = errors.New("could not parse hiscore page")

const publishedSkillCount = 24

const missingGroupMarker = "Unable to find group"

var (
	rankingRowPattern  = regexp.MustCompile(`(?s)<tr class='uc-scroll__table-row[^']*' data-test='group-(\d+)'>(.*?)</tr>`)
	memberRowPattern   = regexp.MustCompile(`(?s)<tr class='uc-scroll__table-row uc-scroll__table-row--type-player[^']*'>(.*?)</tr>`)
	cellPattern        = regexp.MustCompile(`(?s)<td class='uc-scroll__table-cell'[^>]*>(.*?)</td>`)
	linkTextPattern    = regexp.MustCompile(`(?s)<a class='uc-scroll__link'[^>]*>(.*?)</a>`)
	spanValuePattern   = regexp.MustCompile(`(?s)<span>(.*?)</span>`)
	pagePattern        = regexp.MustCompile(`page=(\d+)`)
	groupTitlePattern  = regexp.MustCompile(`(?s)<h3 class='uc-scroll__group-title' data-test='group-(\d+)'>(.*?)</h3>`)
	detailEntryPattern = regexp.MustCompile(`(?s)<dt class='um-detail-list__title um-detail-list__title--type-(\w+)'[^>]*>(.*?)</dt>\s*<dd class='um-detail-list__value um-detail-list__value--type-\w+'[^>]*>(.*?)</dd>`)
	skillIconPattern   = regexp.MustCompile(`ua-skill-icon--(\w+)'>([^<]*)<`)
	tagPattern         = regexp.MustCompile(`<[^>]*>`)
)

func parseRankingPage(document string) (GroupRankingPage, error) {
	matches := rankingRowPattern.FindAllStringSubmatch(document, -1)

	page := GroupRankingPage{
		Rows:     make([]GroupRankingRow, 0, len(matches)),
		LastPage: parseLastPage(document),
	}

	for _, match := range matches {
		row, err := parseRankingRow(match[1], match[2])
		if err != nil {
			return GroupRankingPage{}, err
		}
		page.Rows = append(page.Rows, row)
	}

	return page, nil
}

func parseRankingRow(groupId string, body string) (GroupRankingRow, error) {
	cells := cellPattern.FindAllStringSubmatch(body, -1)

	if len(cells) < 4 {
		return GroupRankingRow{}, errors.Join(ErrParse,
			fmt.Errorf("leaderboard row for group %s has %d cells, expected at least 4", groupId, len(cells)))
	}

	rank, err := parseNumber(cells[0][1])
	if err != nil {
		return GroupRankingRow{}, errors.Join(ErrParse, fmt.Errorf("rank for group %s: %w", groupId, err))
	}

	totalLevel, err := parseNumber(extractSpanValue(cells[2][1]))
	if err != nil {
		return GroupRankingRow{}, errors.Join(ErrParse, fmt.Errorf("total level for group %s: %w", groupId, err))
	}

	totalExperience, err := parseNumber(cells[3][1])
	if err != nil {
		return GroupRankingRow{}, errors.Join(ErrParse, fmt.Errorf("total experience for group %s: %w", groupId, err))
	}

	return GroupRankingRow{
		GroupId:         groupId,
		Rank:            int(rank),
		Name:            extractLinkText(cells[1][1]),
		Prestiged:       strings.Contains(body, "uc-prestige-icon"),
		TotalLevel:      int(totalLevel),
		TotalExperience: totalExperience,
	}, nil
}

func parseLastPage(document string) int {
	last := 1
	for _, match := range pagePattern.FindAllStringSubmatch(document, -1) {
		if page, err := strconv.Atoi(match[1]); err == nil && page > last {
			last = page
		}
	}

	return last
}

func parseGroupDetail(document string) (GroupDetail, error) {
	title := groupTitlePattern.FindStringSubmatch(document)
	if title == nil {
		if !strings.Contains(document, missingGroupMarker) {
			return GroupDetail{}, errors.Join(ErrParse, errors.New("group page had no title and no missing-group notice"))
		}

		return GroupDetail{}, ErrGroupNotFound
	}

	detail := GroupDetail{
		GroupId: title[1],
		Name:    decodeText(title[2]),
	}

	detail.Skills = parseGroupSummary(document, &detail)

	members, err := parseGroupMembers(document)
	if err != nil {
		return GroupDetail{}, err
	}
	detail.Members = members

	if detail.TotalExperience == 0 {
		for _, member := range members {
			detail.TotalExperience += member.Experience
		}
	}

	return detail, nil
}

func parseGroupSummary(document string, detail *GroupDetail) []GroupSkill {
	levels := make(map[string]int)
	experience := make(map[string]int64)
	order := make([]string, 0, publishedSkillCount)

	for _, entry := range detailEntryPattern.FindAllStringSubmatch(document, -1) {
		entryType, label, rawValue := entry[1], entry[2], entry[3]

		value, err := parseNumber(rawValue)
		if err != nil {
			continue
		}

		switch entryType {
		case "stat":
			if strings.Contains(strings.ToLower(stripTags(label)), "size") {
				detail.Size = int(value)
			}
		case "total":
			if strings.Contains(strings.ToLower(stripTags(label)), "level") {
				detail.TotalLevel = int(value)
			} else {
				detail.TotalExperience = value
			}
		case "level", "xp":
			icon := skillIconPattern.FindStringSubmatch(label)
			if icon == nil {
				continue
			}
			name := decodeText(icon[2])

			if entryType == "level" {
				if _, seen := levels[name]; !seen {
					order = append(order, name)
				}
				levels[name] = int(value)
			} else {
				experience[name] = value
			}
		}
	}

	skills := make([]GroupSkill, 0, len(order))
	for _, name := range order {
		skills = append(skills, GroupSkill{
			Name:       name,
			Level:      levels[name],
			Experience: experience[name],
		})
	}

	return skills
}

func parseGroupMembers(document string) ([]GroupMember, error) {
	matches := memberRowPattern.FindAllStringSubmatch(document, -1)

	members := make([]GroupMember, 0, len(matches))
	for _, match := range matches {
		cells := cellPattern.FindAllStringSubmatch(match[1], -1)

		if len(cells) < 3 {
			return nil, errors.Join(ErrParse, fmt.Errorf("member row has %d cells, expected at least 3", len(cells)))
		}

		if isVacantSlot(cells[1][1]) {
			continue
		}

		level, err := parseNumber(cells[1][1])
		if err != nil {
			return nil, errors.Join(ErrParse, fmt.Errorf("member level: %w", err))
		}

		experience, err := parseNumber(cells[2][1])
		if err != nil {
			return nil, errors.Join(ErrParse, fmt.Errorf("member experience: %w", err))
		}

		members = append(members, GroupMember{
			RunescapeName: extractLinkText(cells[0][1]),
			Level:         int(level),
			Experience:    experience,
		})
	}

	return members, nil
}

func extractLinkText(cell string) string {
	if match := linkTextPattern.FindStringSubmatch(cell); match != nil {
		return decodeText(match[1])
	}

	return decodeText(cell)
}

func extractSpanValue(cell string) string {
	if match := spanValuePattern.FindStringSubmatch(cell); match != nil {
		return match[1]
	}

	return cell
}

const vacantSlotMarker = "-"

func isVacantSlot(cell string) bool {
	return strings.TrimSpace(stripTags(cell)) == vacantSlotMarker
}

func parseNumber(value string) (int64, error) {
	cleaned := strings.ReplaceAll(stripTags(value), ",", "")
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return 0, fmt.Errorf("no number in %q", value)
	}

	return strconv.ParseInt(cleaned, 10, 64)
}

func decodeText(fragment string) string {
	raw := strings.TrimSpace(stripTags(fragment))
	if !utf8.ValidString(raw) {
		raw = widenLatin1(raw)
	}

	text := html.UnescapeString(raw)

	return strings.ReplaceAll(text, " ", " ")
}

func widenLatin1(text string) string {
	var builder strings.Builder
	builder.Grow(len(text))
	for i := 0; i < len(text); i++ {
		builder.WriteRune(rune(text[i]))
	}

	return builder.String()
}

func stripTags(fragment string) string {
	return tagPattern.ReplaceAllString(fragment, "")
}
