package osrs

import (
	"errors"
	"strings"
	"testing"
)

func TestDecodeTextWidensBeforeUnescaping(t *testing.T) {
	if got := decodeText("Caf&eacute; Bj\xf8rn"); got != "Café Bjørn" {
		t.Fatalf("expected an entity and a Latin-1 byte in one name to both decode, got %q", got)
	}
}

func TestDecodeTextLeavesValidUtf8Alone(t *testing.T) {
	if got := decodeText("Caf&eacute;"); got != "Café" {
		t.Fatalf("expected entity-only text to decode cleanly, got %q", got)
	}
}

func TestDecodeTextNormalisesNonBreakingSpace(t *testing.T) {
	if got := decodeText("Deli\xa0Cashier"); got != "Deli Cashier" {
		t.Fatalf("expected a non-breaking space to become an ordinary space, got %q", got)
	}
	if got := decodeText("Deli&nbsp;Cashier"); got != "Deli Cashier" {
		t.Fatalf("expected an nbsp entity to become an ordinary space, got %q", got)
	}
}

func TestParseGroupDetailDistinguishesParseFailureFromMissingGroup(t *testing.T) {
	_, err := parseGroupDetail("<html><body>something that is not a hiscore page</body></html>")
	if !errors.Is(err, ErrParse) {
		t.Fatalf("expected unrecognised markup to be a parse failure, got %v", err)
	}
	if errors.Is(err, ErrGroupNotFound) {
		t.Fatal("expected a markup change to not masquerade as every group disbanding")
	}
}

func TestParseGroupDetailReadsSizeFromItsLabel(t *testing.T) {
	detail, err := parseGroupDetail(fixture(t, "group_pid.html"))
	if err != nil {
		t.Fatalf("expected the group page to parse, got %v", err)
	}

	if detail.Size != 5 {
		t.Fatalf("expected size 5, got %d", detail.Size)
	}
}

func TestParseGroupDetailIgnoresUnlabelledStats(t *testing.T) {
	document := fixture(t, "group_pid.html")
	extra := `<dt class='um-detail-list__title um-detail-list__title--type-stat' data-js-type='stat'>
        <span class=''>Something else</span>
    </dt>
    <dd class='um-detail-list__value um-detail-list__value--type-stat' data-js-type='stat'>99</dd>`
	document = strings.Replace(document, "<dl class='um-detail-list'>", "<dl class='um-detail-list'>"+extra, 1)

	detail, err := parseGroupDetail(document)
	if err != nil {
		t.Fatalf("expected the page to parse, got %v", err)
	}

	if detail.Size != 5 {
		t.Fatalf("expected an unrelated stat to not become the group size, got %d", detail.Size)
	}
}
