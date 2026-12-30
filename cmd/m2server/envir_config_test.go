package main

import "testing"

func TestAdminAndDenyNameLists(t *testing.T) {
	prevAdmin := adminAccounts
	prevDeny := denyChrNames
	t.Cleanup(func() {
		adminAccounts = prevAdmin
		denyChrNames = prevDeny
	})

	adminAccounts = map[string]bool{"gm": true}
	denyChrNames = map[string]bool{"admin": true}

	if !isAdminAccount("GM") {
		t.Fatal("admin lookup should be case-insensitive")
	}
	if isAdminAccount("player") {
		t.Fatal("unknown account should not be admin")
	}

	if !isChrNameDenied(" Admin ") {
		t.Fatal("denied name should trim and ignore case")
	}
	if isChrNameDenied("Hero") {
		t.Fatal("normal name should be allowed")
	}
}

func TestSellOffItemAllowList(t *testing.T) {
	prev := allowSellOff
	t.Cleanup(func() { allowSellOff = prev })

	allowSellOff = map[string]bool{}
	if !isSellOffItemAllowed("Meat") {
		t.Fatal("empty allow list should allow all")
	}

	allowSellOff = map[string]bool{"meat": true}
	if !isSellOffItemAllowed("Meat") {
		t.Fatal("allowed item should pass")
	}
	if isSellOffItemAllowed("WoodenSword") {
		t.Fatal("item not in allow list should be rejected")
	}
}
