#import <AppKit/AppKit.h>

static NSMenu *mainMenu;
static NSMenu *currentMenu;

void ticketboxCreateMainMenu(void) {
	mainMenu = [[NSMenu alloc] initWithTitle:@"Main"];
	[NSApp setMainMenu:mainMenu];
}

void ticketboxAddMainMenu(const char *title) {
	NSString *menuTitle = [NSString stringWithUTF8String:title];
	NSMenuItem *item = [[NSMenuItem alloc] initWithTitle:menuTitle action:nil keyEquivalent:@""];
	currentMenu = [[NSMenu alloc] initWithTitle:menuTitle];
	[item setSubmenu:currentMenu];
	[mainMenu addItem:item];
}

void ticketboxAddMenuItem(const char *title, const char *selector, const char *key, unsigned long modifiers) {
	if (!currentMenu) {
		return;
	}
	NSMenuItem *item = [[NSMenuItem alloc]
		initWithTitle:[NSString stringWithUTF8String:title]
		action:NSSelectorFromString([NSString stringWithUTF8String:selector])
		keyEquivalent:[NSString stringWithUTF8String:key]];
	[item setKeyEquivalentModifierMask:(NSEventModifierFlags)modifiers];
	[item setTarget:nil];
	[currentMenu addItem:item];
}

void ticketboxAddMenuSeparator(void) {
	if (!currentMenu) {
		return;
	}
	[currentMenu addItem:[NSMenuItem separatorItem]];
}
