package models

import (
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"
)

func TestListingPriceParseAndFormat(t *testing.T) {
	valid := []struct {
		input  string
		units  int64
		format string
	}{
		{"0", 0, "0.0000"},
		{"0.0001", 1, "0.0001"},
		{"125", 1250000, "125.0000"},
		{"125.5", 1255000, "125.5000"},
		{"9999999999999.9999", 99999999999999999, "9999999999999.9999"},
	}
	for _, tc := range valid {
		units, err := ParsePriceUnits(tc.input)
		if err != nil {
			t.Fatalf("ParsePriceUnits(%q) unexpected error: %v", tc.input, err)
		}
		if units != tc.units {
			t.Errorf("ParsePriceUnits(%q) = %d, want %d", tc.input, units, tc.units)
		}
		if got := FormatPriceAmount(units); got != tc.format {
			t.Errorf("FormatPriceAmount(%d) = %q, want %q", units, got, tc.format)
		}
	}

	invalid := []string{
		"",
		"-1",
		"01",
		"1.",
		".5",
		"1.12345",
		"10000000000000",
		" 10",
		"10\n",
		"abc",
	}
	for _, input := range invalid {
		if _, err := ParsePriceUnits(input); !errors.Is(err, ErrInvalidListingPrice) {
			t.Errorf("ParsePriceUnits(%q) err = %v, want ErrInvalidListingPrice", input, err)
		}
	}
}

func TestTeamRolesAndPermissions(t *testing.T) {
	if TeamRoleOwner.Level() <= TeamRoleAdmin.Level() || TeamRoleAdmin.Level() <= TeamRoleMember.Level() {
		t.Fatal("expected role hierarchy owner > admin > member")
	}
	if !TeamRoleOwner.IsAtLeast(TeamRoleAdmin) || TeamRoleMember.IsAtLeast(TeamRoleAdmin) {
		t.Fatal("IsAtLeast mismatch")
	}
	if len(TeamRoleOwner.Permissions()) != 7 {
		t.Fatalf("owner permissions count = %d, want 7", len(TeamRoleOwner.Permissions()))
	}
	if !TeamRoleAdmin.HasPermission(PermissionUpdateTeam) ||
		!TeamRoleAdmin.HasPermission(PermissionCreateInvitation) ||
		!TeamRoleAdmin.HasPermission(PermissionCancelInvitation) ||
		TeamRoleAdmin.HasPermission(PermissionDeleteTeam) ||
		TeamRoleAdmin.HasPermission(PermissionRemoveMember) {
		t.Fatal("admin permissions mismatch")
	}
	if len(TeamRoleMember.Permissions()) != 0 {
		t.Fatalf("member permissions count = %d, want 0", len(TeamRoleMember.Permissions()))
	}

	assignable := AssignableTeamRoles()
	if len(assignable) != 2 || assignable[0].Value != "admin" || assignable[1].Value != "member" {
		t.Fatalf("unexpected assignable roles: %+v", assignable)
	}
	if _, ok := ParseTeamRole("superadmin"); ok {
		t.Fatal("expected superadmin to be rejected")
	}
	if got := TeamRoleOwner.Label(); got != "Owner" {
		t.Fatalf("TeamRoleOwner.Label() = %q, want Owner", got)
	}
}

func TestReservedTeamNames(t *testing.T) {
	for _, name := range []string{"settings", "  LOGIN ", "404", "listings", "publisher", "sitemap.xml", "custom-route"} {
		if !IsReservedTeamName(name, "custom-route") {
			t.Errorf("expected %q to be reserved", name)
		}
		if !errors.Is(ValidateTeamName(name, "custom-route"), ErrReservedTeamName) {
			t.Errorf("expected ValidateTeamName(%q) to return ErrReservedTeamName", name)
		}
	}
	if IsReservedTeamName("Oakwood Estates") {
		t.Error("expected Oakwood Estates not to be reserved")
	}
}

func TestPickUniqueSlug(t *testing.T) {
	tests := []struct {
		base     string
		existing []string
		want     string
	}{
		{"oakwood", nil, "oakwood"},
		{"oakwood", []string{"oakwood"}, "oakwood-1"},
		{"oakwood", []string{"oakwood", "oakwood-1", "oakwood-5"}, "oakwood-6"},
		{"oakwood", []string{"oakwood-1", "oakwood-alpha"}, "oakwood-2"},
	}
	for _, tc := range tests {
		if got := pickUniqueSlug(tc.base, tc.existing); got != tc.want {
			t.Errorf("pickUniqueSlug(%q, %v) = %q, want %q", tc.base, tc.existing, got, tc.want)
		}
	}
}

func TestValidatePublisherDisplayName(t *testing.T) {
	valid := []string{
		"Oakwood Realty",
		"Café Homes 🇳🇬",
		strings.Repeat("é", 160),
	}
	for _, name := range valid {
		if err := ValidatePublisherDisplayName(name); err != nil {
			t.Errorf("ValidatePublisherDisplayName(%q) unexpected error: %v", name, err)
		}
	}

	invalid := []string{
		"",
		"   ",
		"\u00A0\u2003",
		"Bad\x00Name",
		"Bad\nName",
		"Bad\u200BName",
		"Bad\u202EName",
		strings.Repeat("a", 161),
	}
	for _, name := range invalid {
		if err := ValidatePublisherDisplayName(name); !errors.Is(err, ErrInvalidPublisherDisplayName) {
			t.Errorf("ValidatePublisherDisplayName(%q) err = %v, want ErrInvalidPublisherDisplayName", name, err)
		}
	}
}

func TestPublicPublisherDisplayName(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	past := now.Add(-time.Minute)
	future := now.Add(time.Minute)
	name := "Oakwood Realty"
	blank := "   "

	if got := PublicPublisherDisplayName(Publisher{ApprovedDisplayName: &name}, now); got != nil {
		t.Fatalf("expected nil when unapproved, got %v", *got)
	}
	if got := PublicPublisherDisplayName(Publisher{ApprovedDisplayName: &name, DisplayNameApprovedAt: &future}, now); got != nil {
		t.Fatalf("expected nil when future-dated, got %v", *got)
	}
	if got := PublicPublisherDisplayName(Publisher{ApprovedDisplayName: &blank, DisplayNameApprovedAt: &past}, now); got != nil {
		t.Fatalf("expected nil when blank, got %v", *got)
	}
	if got := PublicPublisherDisplayName(Publisher{ApprovedDisplayName: &name, DisplayNameApprovedAt: &past}, now); got == nil || *got != name {
		t.Fatalf("expected %q, got %v", name, got)
	}
}

func TestListingRevisionHasCoverImage(t *testing.T) {
	id := uuid.New()
	nilID := uuid.Nil()
	alt := "Front facade"
	blank := "   "

	if (ListingRevision{CoverImageID: nil, CoverImageAlt: &alt}).HasCoverImage() {
		t.Error("expected false with nil cover_image_id")
	}
	if (ListingRevision{CoverImageID: &nilID, CoverImageAlt: &alt}).HasCoverImage() {
		t.Error("expected false with zero UUID")
	}
	if (ListingRevision{CoverImageID: &id, CoverImageAlt: &blank}).HasCoverImage() {
		t.Error("expected false with blank alt")
	}
	if !(ListingRevision{CoverImageID: &id, CoverImageAlt: &alt}).HasCoverImage() {
		t.Error("expected true with valid UUID and alt")
	}
}
