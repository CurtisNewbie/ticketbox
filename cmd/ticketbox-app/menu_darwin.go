package main

/*
#cgo darwin LDFLAGS: -framework AppKit
#include <stdlib.h>
void ticketboxCreateMainMenu(void);
void ticketboxAddMainMenu(const char *title);
void ticketboxAddMenuItem(const char *title, const char *selector, const char *key, unsigned long modifiers);
void ticketboxAddMenuSeparator(void);
*/
import "C"

import "unsafe"

const (
	appKitModifierShift   = 1 << 17
	appKitModifierCommand = 1 << 20
)

type menuItem struct {
	title     string
	selector  string
	key       string
	modifiers uint
	separator bool
}

type menuDescriptor struct {
	title string
	items []menuItem
}

func standardAppMenuItems() []menuItem {
	return []menuItem{
		{title: "Quit Ticketbox", selector: "terminate:", key: "q", modifiers: appKitModifierCommand},
	}
}

func standardWindowMenuItems() []menuItem {
	return []menuItem{
		{title: "Close", selector: "performClose:", key: "w", modifiers: appKitModifierCommand},
		{title: "Minimize", selector: "performMiniaturize:", key: "m", modifiers: appKitModifierCommand},
		{title: "Zoom", selector: "performZoom:"},
	}
}

func standardEditMenuItems() []menuItem {
	return []menuItem{
		{title: "Undo", selector: "undo:", key: "z", modifiers: appKitModifierCommand},
		{title: "Redo", selector: "redo:", key: "z", modifiers: appKitModifierCommand | appKitModifierShift},
		{separator: true},
		{title: "Cut", selector: "cut:", key: "x", modifiers: appKitModifierCommand},
		{title: "Copy", selector: "copy:", key: "c", modifiers: appKitModifierCommand},
		{title: "Paste", selector: "paste:", key: "v", modifiers: appKitModifierCommand},
		{title: "Select All", selector: "selectAll:", key: "a", modifiers: appKitModifierCommand},
	}
}

func standardMainMenu() []menuDescriptor {
	return []menuDescriptor{
		{title: "Ticketbox", items: standardAppMenuItems()},
		{title: "Edit", items: standardEditMenuItems()},
		{title: "Window", items: standardWindowMenuItems()},
	}
}

func installMainMenu() {
	C.ticketboxCreateMainMenu()
	for _, menu := range standardMainMenu() {
		title := C.CString(menu.title)
		C.ticketboxAddMainMenu(title)
		C.free(unsafe.Pointer(title))
		for _, item := range menu.items {
			if item.separator {
				C.ticketboxAddMenuSeparator()
				continue
			}
			itemTitle := C.CString(item.title)
			selector := C.CString(item.selector)
			key := C.CString(item.key)
			C.ticketboxAddMenuItem(itemTitle, selector, key, C.ulong(item.modifiers))
			C.free(unsafe.Pointer(itemTitle))
			C.free(unsafe.Pointer(selector))
			C.free(unsafe.Pointer(key))
		}
	}
}
