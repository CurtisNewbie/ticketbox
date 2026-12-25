#import <AppKit/AppKit.h>
#import <WebKit/WebKit.h>

WKWebView *ticketboxWebViewForWindow(void *window);

@interface TicketboxCertificateTrustDelegate : NSObject <WKNavigationDelegate>
@end

@implementation TicketboxCertificateTrustDelegate

- (void)webView:(WKWebView *)webView
	didReceiveAuthenticationChallenge:(NSURLAuthenticationChallenge *)challenge
	completionHandler:(void (^)(NSURLSessionAuthChallengeDisposition, NSURLCredential *))completionHandler {
	NSURLProtectionSpace *space = [challenge protectionSpace];
	if ([[space authenticationMethod] isEqualToString:NSURLAuthenticationMethodServerTrust]) {
		NSString *host = [[space host] lowercaseString];
		if ([host isEqualToString:@"127.0.0.1"] || [host isEqualToString:@"localhost"] || [host isEqualToString:@"::1"]) {
			completionHandler(
				NSURLSessionAuthChallengeUseCredential,
				[NSURLCredential credentialForTrust:[space serverTrust]]);
			return;
		}
	}
	completionHandler(NSURLSessionAuthChallengePerformDefaultHandling, nil);
}

@end

static TicketboxCertificateTrustDelegate *certificateTrustDelegate;

void ticketboxInstallCertificateTrustDelegate(void *window) {
	WKWebView *webView = ticketboxWebViewForWindow(window);
	if (!webView) {
		NSLog(@"ticketbox-app: web view content view is not a WKWebView; certificate trust delegate not installed");
		return;
	}
	if (!certificateTrustDelegate) {
		certificateTrustDelegate = [[TicketboxCertificateTrustDelegate alloc] init];
	}
	[webView setNavigationDelegate:certificateTrustDelegate];
}
