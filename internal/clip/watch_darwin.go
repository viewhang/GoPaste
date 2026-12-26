package clip

/*
#cgo CFLAGS: -x objective-c -fblocks
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
#include <stdbool.h>

// 连续复制时短暂提速，避免每秒复制一次就长期保持高频检查
enum {
	regularMS = 80,
	burstMS = 50,
	burstChecks = 200 / burstMS,
	// 锁屏间隔不超过旧版的 300 毫秒
	lockedMS = 250,
};

// startClipboardWatch 只在系统计数变化时进入 Go，读取内容与来源仍由主线程完成
static void *startClipboardWatch(int64_t initial, bool locked, uintptr_t callback) {
	void (^changed)(void) = (void (^)(void))callback;
	NSPasteboard *board = NSPasteboard.generalPasteboard;
	// 停止方和监听线程各持有一次引用，暂停时可立即中断等待
	dispatch_semaphore_t stop = dispatch_semaphore_create(0);
	dispatch_retain(stop);
	NSThread *thread = [[NSThread alloc] initWithBlock:^{
		NSInteger last = initial;
		int remaining = 0;
		for (;;) {
			int ms = locked ? lockedMS : (remaining ? burstMS : regularMS);
			dispatch_time_t deadline = dispatch_time(DISPATCH_TIME_NOW, ms * NSEC_PER_MSEC);
			if (dispatch_semaphore_wait(stop, deadline) == 0) break;
			@autoreleasepool {
				NSInteger current = board.changeCount;
				if (current != last) {
					last = current;
					remaining = burstChecks;
					changed();
				} else if (remaining) {
					remaining--;
				}
			}
		}
		dispatch_release(stop);
	}];
	// 更低的服务等级会让系统合并短时等待，连续复制时可能错过中间内容
	thread.qualityOfService = NSQualityOfServiceDefault;
	[thread start];
	[thread release];
	return stop;
}

// stopClipboardWatch 通知线程退出，主线程无需等待本轮检查结束
static void stopClipboardWatch(void *handle) {
	dispatch_semaphore_t stop = handle;
	dispatch_semaphore_signal(stop);
	dispatch_release(stop);
}
*/
import "C"

import "github.com/ebitengine/purego/objc"

// watchClipboard 由系统线程持有变化回调，线程退出后释放
func watchClipboard(last int64, locked bool, changed func()) func() {
	callback := objc.NewBlock(func(_ objc.Block) { changed() })
	defer callback.Release()
	stop := C.startClipboardWatch(C.int64_t(last), C.bool(locked), C.uintptr_t(callback))
	return func() { C.stopClipboardWatch(stop) }
}
