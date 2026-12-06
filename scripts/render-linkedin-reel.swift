import AppKit
import Foundation

let root = CommandLine.arguments.count > 1 ? CommandLine.arguments[1] : FileManager.default.currentDirectoryPath
let outDir = CommandLine.arguments.count > 2 ? CommandLine.arguments[2] : NSTemporaryDirectory()
let size = NSSize(width: 1080, height: 1920)
let teal = NSColor(calibratedRed: 0.28, green: 0.88, blue: 0.73, alpha: 1)
let pale = NSColor(calibratedRed: 0.95, green: 0.97, blue: 0.96, alpha: 1)
let muted = NSColor(calibratedRed: 0.66, green: 0.75, blue: 0.80, alpha: 1)
let yellow = NSColor(calibratedRed: 0.96, green: 0.82, blue: 0.44, alpha: 1)
let bg = NSColor(calibratedRed: 0.03, green: 0.08, blue: 0.11, alpha: 1)
let chalk = "Chalkboard"
let mono = "Menlo"

func font(_ name: String, _ size: CGFloat) -> NSFont { NSFont(name: name, size: size) ?? NSFont.systemFont(ofSize: size) }
func text(_ value: String, at point: NSPoint, size: CGFloat, color: NSColor, mono: Bool = false, align: NSTextAlignment = .left, width: CGFloat = 980) {
  let style = NSMutableParagraphStyle(); style.alignment = align
  let attrs: [NSAttributedString.Key: Any] = [.font: font(mono ? "Menlo" : chalk, size), .foregroundColor: color, .paragraphStyle: style]
  NSString(string: value).draw(in: NSRect(x: point.x, y: point.y, width: width, height: size * 2.0), withAttributes: attrs)
}
func box(_ rect: NSRect, color: NSColor, width: CGFloat = 4) { color.setStroke(); let p = NSBezierPath(rect: rect); p.lineWidth = width; p.stroke() }
func image(_ path: String, in rect: NSRect) { guard let im = NSImage(contentsOfFile: path) else { return }; im.draw(in: rect, from: .zero, operation: .sourceOver, fraction: 1) }
func canvas(_ body: () -> Void) -> NSImage { let im = NSImage(size: size); im.lockFocus(); bg.setFill(); NSRect(origin: .zero, size: size).fill(); box(NSRect(x: 42, y: 42, width: 996, height: 1836), color: teal.withAlphaComponent(0.62), width: 4); box(NSRect(x: 58, y: 58, width: 964, height: 1804), color: muted.withAlphaComponent(0.45), width: 2); body(); im.unlockFocus(); return im }
func save(_ im: NSImage, _ number: Int) throws { guard let tiff = im.tiffRepresentation, let rep = NSBitmapImageRep(data: tiff), let png = rep.representation(using: .png, properties: [:]) else { return }; try png.write(to: URL(fileURLWithPath: "\(outDir)/\(String(format: "%02d", number)).png")) }
func screenshot(_ name: String) -> String { "\(root)/site/src/assets/\(name)" }

let slides: [NSImage] = [
  canvas { text("AToR", at: NSPoint(x: 0, y: 1180), size: 116, color: teal, align: .center); text("Agent to Runtime", at: NSPoint(x: 0, y: 1030), size: 76, color: pale, align: .center); text("From idea to running agents.", at: NSPoint(x: 0, y: 900), size: 48, color: muted, align: .center); text("A local-first control plane for AI work.", at: NSPoint(x: 0, y: 810), size: 38, color: teal, align: .center) },
  canvas { text("$ pip install ator", at: NSPoint(x: 110, y: 1320), size: 46, color: yellow, mono: true); text("$ ator up -f agent.yaml", at: NSPoint(x: 110, y: 1200), size: 43, color: yellow, mono: true); text("$ ator pipeline run -f workflow.yaml", at: NSPoint(x: 110, y: 1080), size: 35, color: yellow, mono: true); text("$ ator logs -f triage", at: NSPoint(x: 110, y: 960), size: 43, color: yellow, mono: true); text("One command surface. Every run inspectable.", at: NSPoint(x: 110, y: 720), size: 43, color: pale); text("Portable definitions  ·  explicit permissions", at: NSPoint(x: 110, y: 640), size: 36, color: teal) },
  canvas { text("SEE THE WHOLE RUNTIME", at: NSPoint(x: 65, y: 1660), size: 52, color: pale); text("Models  ·  agents  ·  runs  ·  health", at: NSPoint(x: 65, y: 1585), size: 34, color: muted); image(screenshot("console-overview.png"), in: NSRect(x: 60, y: 760, width: 960, height: 675)); box(NSRect(x: 60, y: 760, width: 960, height: 675), color: teal, width: 4) },
  canvas { text("THE ARCHITECTURE", at: NSPoint(x: 0, y: 1690), size: 56, color: pale, align: .center); let boxes = [(NSRect(x: 105, y: 1190, width: 350, height: 170), "LOCAL MODELS", "CPU / GPU"), (NSRect(x: 625, y: 1190, width: 350, height: 170), "CLOUD MODELS", "OpenAI  ·  Claude"), (NSRect(x: 105, y: 850, width: 350, height: 170), "MCP TOOLS", "Jira  ·  Gmail  ·  GitHub"), (NSRect(x: 625, y: 850, width: 350, height: 170), "WORKFLOWS", "Parallel  ·  dependent")]; for (r, a, b) in boxes { box(r, color: muted, width: 4); text(a, at: NSPoint(x: r.minX + 25, y: r.minY + 88), size: 32, color: teal); text(b, at: NSPoint(x: r.minX + 25, y: r.minY + 38), size: 25, color: muted) }; teal.setStroke(); let connector = NSBezierPath(); connector.move(to: NSPoint(x: 455, y: 1275)); connector.line(to: NSPoint(x: 625, y: 1275)); connector.lineWidth = 4; connector.stroke(); text("SECRET MANAGER  ·  POLICY  ·  LOGS", at: NSPoint(x: 0, y: 590), size: 32, color: yellow, align: .center) },
  canvas { text("MULTI-AGENT WORKFLOWS", at: NSPoint(x: 65, y: 1660), size: 50, color: pale); text("Plan  ·  build  ·  test  ·  observe", at: NSPoint(x: 65, y: 1585), size: 34, color: muted); image(screenshot("console-workflows.png"), in: NSRect(x: 60, y: 760, width: 960, height: 675)); box(NSRect(x: 60, y: 760, width: 960, height: 675), color: yellow, width: 4) },
  canvas { text("CONNECT THE TOOLS", at: NSPoint(x: 65, y: 1660), size: 52, color: pale); text("MCP catalog  ·  secrets  ·  explicit grants", at: NSPoint(x: 65, y: 1585), size: 32, color: muted); image(screenshot("console-mcp.png"), in: NSRect(x: 60, y: 760, width: 960, height: 675)); box(NSRect(x: 60, y: 760, width: 960, height: 675), color: teal, width: 4) },
  canvas { text("BUILD. RUN. OBSERVE.", at: NSPoint(x: 0, y: 1250), size: 66, color: teal, align: .center); text("Agents that stay portable.", at: NSPoint(x: 0, y: 1100), size: 54, color: pale, align: .center); text("Runs that stay visible.", at: NSPoint(x: 0, y: 1010), size: 54, color: pale, align: .center); text("AToR", at: NSPoint(x: 0, y: 800), size: 102, color: yellow, align: .center); text("ator.buildnautomate.com", at: NSPoint(x: 0, y: 660), size: 34, color: muted, align: .center) }
]
for (i, slide) in slides.enumerated() { try save(slide, i + 1) }
