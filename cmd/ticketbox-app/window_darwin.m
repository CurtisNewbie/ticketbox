#import <AppKit/AppKit.h>

extern void ticketboxOnWindowSizeTerminate(void);
extern int ticketboxOnWindowShouldClose(void *window);

@interface TicketboxWindowCloseDelegate : NSObject <NSWindowDelegate>
- (void)setPreviousDelegate:(id)delegate;
- (BOOL)windowShouldClose:(NSWindow *)sender;
@end

@implementation TicketboxWindowCloseDelegate {
	id previousDelegate;
}

- (void)setPreviousDelegate:(id)delegate {
	previousDelegate = delegate;
}

- (BOOL)windowShouldClose:(NSWindow *)sender {
	return ticketboxOnWindowShouldClose(sender) ? YES : NO;
}

- (void)windowWillClose:(NSNotification *)notification {
	if ([previousDelegate respondsToSelector:@selector(windowWillClose:)]) {
		[previousDelegate windowWillClose:notification];
	}
}
@end

static TicketboxWindowCloseDelegate *windowCloseDelegate;

void ticketboxInstallWindowClosePolicy(void *window) {
	NSWindow *nsWindow = (NSWindow *)window;
	if (!nsWindow) {
		return;
	}
	if (!windowCloseDelegate) {
		windowCloseDelegate = [[TicketboxWindowCloseDelegate alloc] init];
	}
	id currentDelegate = [nsWindow delegate];
	if (currentDelegate == windowCloseDelegate) {
		return;
	}
	[windowCloseDelegate setPreviousDelegate:currentDelegate];
	[nsWindow setDelegate:windowCloseDelegate];
}

void ticketboxMiniaturizeWindow(void *window) {
	NSWindow *nsWindow = (NSWindow *)window;
	if (!nsWindow) {
		return;
	}
	[nsWindow miniaturize:nil];
}

static int observedWidth = 0;
static int observedHeight = 0;

static void ticketboxRecordWindowFrame(NSWindow *window) {
	if (!window) {
		return;
	}
	if (([window styleMask] & NSWindowStyleMaskFullScreen) != 0 || [window isZoomed]) {
		return;
	}
	NSRect frame = [window frame];
	if (frame.size.width > 0) {
		observedWidth = (int)(frame.size.width + 0.5);
	}
	if (frame.size.height > 0) {
		observedHeight = (int)(frame.size.height + 0.5);
	}
}

@interface TicketboxWindowSizeObserver : NSObject
- (void)windowDidResize:(NSNotification *)notification;
- (void)willTerminate:(NSNotification *)notification;
@end

@implementation TicketboxWindowSizeObserver
- (void)windowDidResize:(NSNotification *)notification {
	ticketboxRecordWindowFrame([notification object]);
}

- (void)willTerminate:(NSNotification *)notification {
	ticketboxOnWindowSizeTerminate();
}
@end

static TicketboxWindowSizeObserver *windowSizeObserver;

void ticketboxVisibleScreenSize(void *window, int *width, int *height) {
	NSWindow *nsWindow = (NSWindow *)window;
	NSScreen *screen = nil;
	if (nsWindow) {
		screen = [nsWindow screen];
	}
	if (!screen) {
		screen = [NSScreen mainScreen];
	}
	if (!screen) {
		*width = 0;
		*height = 0;
		return;
	}
	NSRect frame = [screen visibleFrame];
	*width = (int)(frame.size.width + 0.5);
	*height = (int)(frame.size.height + 0.5);
}

void ticketboxObserveWindowSize(void *window) {
	NSWindow *nsWindow = (NSWindow *)window;
	if (!nsWindow) {
		return;
	}
	ticketboxRecordWindowFrame(nsWindow);
	if (!windowSizeObserver) {
		windowSizeObserver = [[TicketboxWindowSizeObserver alloc] init];
	}
	NSNotificationCenter *center = [NSNotificationCenter defaultCenter];
	[center addObserver:windowSizeObserver
		selector:@selector(windowDidResize:)
		name:NSWindowDidResizeNotification
		object:nsWindow];
	[center addObserver:windowSizeObserver
		selector:@selector(willTerminate:)
		name:NSApplicationWillTerminateNotification
		object:nil];
}

int ticketboxObservedWindowSize(int *width, int *height) {
	if (observedWidth <= 0 || observedHeight <= 0) {
		return 0;
	}
	*width = observedWidth;
	*height = observedHeight;
	return 1;
}
