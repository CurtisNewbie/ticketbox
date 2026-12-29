// Seam: desktop app standard Edit menu contract — pure Go menu item definitions consumed by the native AppKit menu builder.
package main

import "testing"

func assertMenuItems(t *testing.T, got, want []menuItem) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("menu items returned %d items, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("item %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func assertMainMenus(t *testing.T, got, want []menuDescriptor) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("standardMainMenu() returned %d menus, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].title != want[i].title {
			t.Errorf("menu %d title = %q, want %q", i, got[i].title, want[i].title)
		}
		if len(got[i].items) != len(want[i].items) {
			t.Fatalf("menu %d items = %d, want %d", i, len(got[i].items), len(want[i].items))
		}
		for j := range want[i].items {
			if got[i].items[j] != want[i].items[j] {
				t.Errorf("menu %d item %d = %+v, want %+v", i, j, got[i].items[j], want[i].items[j])
			}
		}
	}
}

func TestStandardEditMenuItems(t *testing.T) {
	want := []menuItem{
		{title: "Undo", selector: "undo:", key: "z", modifiers: 1 << 20},
		{title: "Redo", selector: "redo:", key: "z", modifiers: (1 << 20) | (1 << 17)},
		{separator: true},
		{title: "Cut", selector: "cut:", key: "x", modifiers: 1 << 20},
		{title: "Copy", selector: "copy:", key: "c", modifiers: 1 << 20},
		{title: "Paste", selector: "paste:", key: "v", modifiers: 1 << 20},
		{title: "Select All", selector: "selectAll:", key: "a", modifiers: 1 << 20},
	}
	assertMenuItems(t, standardEditMenuItems(), want)
}

func TestStandardAppMenuItems(t *testing.T) {
	want := []menuItem{
		{title: "Quit Ticketbox", selector: "terminate:", key: "q", modifiers: 1 << 20},
	}
	assertMenuItems(t, standardAppMenuItems(), want)
}

func TestStandardWindowMenuItems(t *testing.T) {
	want := []menuItem{
		{title: "Close", selector: "performClose:", key: "w", modifiers: 1 << 20},
		{title: "Minimize", selector: "performMiniaturize:", key: "m", modifiers: 1 << 20},
		{title: "Zoom", selector: "performZoom:"},
	}
	assertMenuItems(t, standardWindowMenuItems(), want)
}

func TestStandardMainMenu(t *testing.T) {
	want := []menuDescriptor{
		{title: "Ticketbox", items: standardAppMenuItems()},
		{title: "Edit", items: standardEditMenuItems()},
		{title: "Window", items: standardWindowMenuItems()},
	}
	assertMainMenus(t, standardMainMenu(), want)
}
