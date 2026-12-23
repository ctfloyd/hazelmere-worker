package osrs

import "testing"

func TestParseGroupDetailDropsVacantSlots(t *testing.T) {
	detail, err := parseGroupDetail(fixture(t, "group_unranked_member.html"))
	if err != nil {
		t.Fatalf("expected a partly-filled group to parse, got %v", err)
	}

	for _, member := range detail.Members {
		if member.Level == 0 && member.Experience == 0 {
			t.Fatalf("expected vacant slots to be dropped, found %+v", member)
		}
		if NormaliseGroupName(member.RunescapeName) == "space available" {
			t.Fatalf("expected the vacant slot placeholder to be dropped, found %+v", member)
		}
	}

	if len(detail.Members) != 4 {
		t.Fatalf("expected 4 real members, got %d: %+v", len(detail.Members), detail.Members)
	}
}

func TestVacantSlotsDoNotInflateGroupSize(t *testing.T) {
	detail, err := parseGroupDetail(fixture(t, "group_unranked_member.html"))
	if err != nil {
		t.Fatalf("expected the group to parse, got %v", err)
	}

	if detail.Size < len(detail.Members) {
		t.Fatalf("expected configured size %d to be at least the member count %d", detail.Size, len(detail.Members))
	}
}

func TestIsPlaceholderGroupName(t *testing.T) {
	if !IsPlaceholderGroupName("Group name not set") {
		t.Fatal("expected the unnamed-group placeholder to be recognised")
	}
	if !IsPlaceholderGroupName("  group name NOT set ") {
		t.Fatal("expected the placeholder check to ignore case and padding")
	}
	if IsPlaceholderGroupName("pid") {
		t.Fatal("expected a real group name to not be treated as a placeholder")
	}
}

func TestIsVacantSlot(t *testing.T) {
	if !isVacantSlot("-") {
		t.Fatal("expected a dash to mark a vacant slot")
	}
	if !isVacantSlot("<span>-</span>") {
		t.Fatal("expected markup around a dash to still mark a vacant slot")
	}
	if isVacantSlot("1,432") {
		t.Fatal("expected a real figure to not mark a vacant slot")
	}
}

func TestHiscoreInstancePerMode(t *testing.T) {
	if GroupModeGroupIronman.hiscoreInstance() == GroupModeHardcoreGroupIronman.hiscoreInstance() {
		t.Fatal("expected standard and hardcore group ironman to use different hiscore instances")
	}
	if GroupModeGroupIronman.hiscoreInstance() != "m=hiscore_oldschool_ironman" {
		t.Fatalf("unexpected instance for standard group ironman: %s", GroupModeGroupIronman.hiscoreInstance())
	}
	if GroupModeHardcoreGroupIronman.hiscoreInstance() != "m=hiscore_oldschool_hardcore_ironman" {
		t.Fatalf("unexpected instance for hardcore group ironman: %s", GroupModeHardcoreGroupIronman.hiscoreInstance())
	}
}
