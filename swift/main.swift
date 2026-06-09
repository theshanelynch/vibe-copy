import Cocoa

let app = NSApplication.shared
app.setActivationPolicy(.accessory)  // No Dock icon — matches LSUIElement=true
let delegate = AppDelegate()
app.delegate = delegate
app.run()
