#import <AppKit/AppKit.h>
#import <WebKit/WebKit.h>

@interface TicketboxFilePickerDelegate : NSObject <WKUIDelegate>
@end

@implementation TicketboxFilePickerDelegate

- (void)webView:(WKWebView *)webView
	runOpenPanelWithParameters:(WKOpenPanelParameters *)parameters
	initiatedByFrame:(WKFrameInfo *)frame
	completionHandler:(void (^)(NSArray<NSURL *> *))completionHandler {
	NSOpenPanel *panel = [NSOpenPanel openPanel];
	[panel setCanChooseFiles:YES];
	[panel setCanChooseDirectories:[parameters allowsDirectories]];
	[panel setAllowsMultipleSelection:[parameters allowsMultipleSelection]];
	void (^handler)(NSModalResponse) = ^(NSModalResponse response) {
		if (response == NSModalResponseOK) {
			completionHandler([panel URLs]);
		} else {
			completionHandler(nil);
		}
	};
	NSWindow *window = [webView window];
	if (window) {
		[panel beginSheetModalForWindow:window completionHandler:handler];
	} else {
		[panel beginWithCompletionHandler:handler];
	}
}

@end

static TicketboxFilePickerDelegate *filePickerDelegate;

void *ticketboxCreateAutoreleasePool(void) {
	return (void *)[[NSAutoreleasePool alloc] init];
}

void ticketboxDrainAutoreleasePool(void *pool) {
	[(NSAutoreleasePool *)pool drain];
}

static WKWebView *ticketboxWebViewForWindow(void *window) {
	if (!window) {
		return nil;
	}
	NSView *contentView = [(NSWindow *)window contentView];
	if (![contentView isKindOfClass:[WKWebView class]]) {
		return nil;
	}
	return (WKWebView *)contentView;
}

void ticketboxInstallFilePickerDelegate(void *window) {
	WKWebView *webView = ticketboxWebViewForWindow(window);
	if (!webView) {
		NSLog(@"ticketbox-app: web view content view is not a WKWebView; file picker delegate not installed");
		return;
	}
	if (!filePickerDelegate) {
		filePickerDelegate = [[TicketboxFilePickerDelegate alloc] init];
	}
	[webView setUIDelegate:filePickerDelegate];
}

int ticketboxFilePickerDelegateReady(void *window) {
	WKWebView *webView = ticketboxWebViewForWindow(window);
	if (!webView) {
		return 0;
	}
	id<WKUIDelegate> delegate = [webView UIDelegate];
	if (!delegate) {
		return 0;
	}
	SEL selector = @selector(webView:runOpenPanelWithParameters:initiatedByFrame:completionHandler:);
	return [delegate respondsToSelector:selector] ? 1 : 0;
}
