#import <AppKit/AppKit.h>
#import <objc/runtime.h>
#import <stdlib.h>

static const void *ticketboxKeyMuteGuardKey = &ticketboxKeyMuteGuardKey;

static IMP ticketboxOriginalKeyDown;
static IMP ticketboxOriginalNoResponderFor;

static BOOL ticketboxClassImplementsSelector(Class cls, SEL selector) {
	unsigned int count = 0;
	Method *methods = class_copyMethodList(cls, &count);
	BOOL found = NO;
	for (unsigned int i = 0; i < count; i++) {
		if (method_getName(methods[i]) == selector) {
			found = YES;
			break;
		}
	}
	free(methods);
	return found;
}

static IMP ticketboxInstallSelectorHook(Class cls, SEL selector, IMP replacement) {
	Method inherited = class_getInstanceMethod(cls, selector);
	IMP original = inherited ? method_getImplementation(inherited) : NULL;
	const char *types = inherited ? method_getTypeEncoding(inherited) : "v@:";
	if (ticketboxClassImplementsSelector(cls, selector)) {
		method_setImplementation(inherited, replacement);
	} else {
		class_addMethod(cls, selector, replacement, types);
	}
	return original;
}

static void ticketboxKeyMuteKeyDown(id self, SEL selector, NSEvent *event) {
	if (objc_getAssociatedObject(self, ticketboxKeyMuteGuardKey)) {
		return;
	}
	if (ticketboxOriginalKeyDown) {
		((void (*)(id, SEL, NSEvent *))ticketboxOriginalKeyDown)(self, selector, event);
	}
}

static void ticketboxKeyMuteNoResponderFor(id self, SEL selector, SEL forwarded) {
	if (forwarded == @selector(keyDown:) && objc_getAssociatedObject(self, ticketboxKeyMuteGuardKey)) {
		return;
	}
	if (ticketboxOriginalNoResponderFor) {
		((void (*)(id, SEL, SEL))ticketboxOriginalNoResponderFor)(self, selector, forwarded);
	}
}

void ticketboxInstallKeyMuteGuard(void *window) {
	NSWindow *nsWindow = (NSWindow *)window;
	if (!nsWindow) {
		return;
	}
	if (objc_getAssociatedObject(nsWindow, ticketboxKeyMuteGuardKey)) {
		return;
	}
	Class cls = [NSWindow class];
	static BOOL hooked = NO;
	if (!hooked) {
		ticketboxOriginalKeyDown = ticketboxInstallSelectorHook(cls, @selector(keyDown:), (IMP)ticketboxKeyMuteKeyDown);
		ticketboxOriginalNoResponderFor = ticketboxInstallSelectorHook(cls, @selector(noResponderFor:), (IMP)ticketboxKeyMuteNoResponderFor);
		hooked = YES;
	}
	objc_setAssociatedObject(nsWindow, ticketboxKeyMuteGuardKey, @YES, OBJC_ASSOCIATION_RETAIN_NONATOMIC);
}
