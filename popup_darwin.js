// Run in a separate macOS process. A nonactivating panel keeps keyboard
// focus in the app the user is working in.
ObjC.import('AppKit')
function run() {
    const app = $.NSApplication.sharedApplication
    app.setActivationPolicy($.NSApplicationActivationPolicyAccessory)
    app.finishLaunching
    const rect = $.NSMakeRect(0, 0, 580, 364)
    const panel = $.NSPanel.alloc.initWithContentRectStyleMaskBackingDefer(
        rect, $.NSWindowStyleMaskTitled | $.NSWindowStyleMaskClosable |
        $.NSWindowStyleMaskNonactivatingPanel, $.NSBackingStoreBuffered, false)
    panel.title = 'countshow'
    panel.hidesOnDeactivate = false
    panel.releasedWhenClosed = false
    panel.level = $.NSFloatingWindowLevel
    panel.collectionBehavior = $.NSWindowCollectionBehaviorCanJoinAllSpaces |
        $.NSWindowCollectionBehaviorFullScreenAuxiliary
    const rgb = (r,g,b) => $.NSColor.colorWithSRGBRedGreenBlueAlpha(r/255,g/255,b/255,1)
    panel.backgroundColor = rgb(14,21,36)
    const screen = $.NSScreen.mainScreen.visibleFrame
    panel.setFrameTopLeftPoint($.NSMakePoint(screen.origin.x+screen.size.width-600,
                                            screen.origin.y+screen.size.height-20))
    const text = $.NSTextField.labelWithString('')
    text.frame = $.NSMakeRect(18, 10, 548, 340)
    const font = $.NSFont.fontWithNameSize('Menlo-Bold',14)
    panel.contentView.addSubview(text)
    const colors = {90:rgb(155,172,190),91:rgb(255,119,143),92:rgb(106,239,178),
        93:rgb(255,208,124),94:rgb(134,159,255),95:rgb(238,147,255),
        96:rgb(125,227,255),97:rgb(241,247,255)}
    const input = $.NSFileHandle.fileHandleWithStandardInput
    let pending = '', opened = false
    while (!opened || Number(panel.visible) === 1) {
        const data = input.availableData
        if (Number(data.length) === 0) break
        pending += ObjC.unwrap($.NSString.alloc.initWithDataEncoding(data, $.NSUTF8StringEncoding))
        const lines = pending.split('\n')
        pending = lines.pop()
        if (lines.length) {
            const frame = JSON.parse(lines.pop())
            const line = $.NSMutableAttributedString.alloc.init
            line.mutableString.setString(frame.text)
            line.addAttributeValueRange($.NSFontAttributeName, font, $.NSMakeRange(0,frame.text.length))
            for (const [start,len,ink] of frame.runs) {
                line.addAttributeValueRange($.NSForegroundColorAttributeName, colors[ink], $.NSMakeRange(start,len))
            }
            text.attributedStringValue = line
            if (!opened) {
                panel.orderFrontRegardless
                opened = true
            }
            panel.displayIfNeeded
            for (let i=0; i<15; i++) {
                const e = app.nextEventMatchingMaskUntilDateInModeDequeue(
                    $.NSEventMaskAny, $.NSDate.distantPast, $.NSDefaultRunLoopMode, true)
                if (e.isNil()) break
                app.sendEvent(e)
            }
        }
    }
}
