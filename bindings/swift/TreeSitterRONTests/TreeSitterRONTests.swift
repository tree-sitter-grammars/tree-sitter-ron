import XCTest
import SwiftTreeSitter
import TreeSitterRON

final class TreeSitterRONTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_ron())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading Rusty Object Notation (RON) grammar")
    }
}
