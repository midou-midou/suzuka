import XCTest
@testable import Alma

final class ChatTailTests: XCTestCase {
    /// Agent chats hold the sent exchange at the top of the reading area.
    func testAgentChatsHoldTheSentExchange() {
        XCTAssertTrue(ChatView.holdsSentExchange(personal: false))
    }

    /// ChatView must stay backed by the flat UICollectionView list and never
    /// regress to SwiftUI's LazyVStack + eager-tail split.
    func testChatViewUsesFlatCollectionView() throws {
        let url = URL(fileURLWithPath: #filePath)
            .deletingLastPathComponent().deletingLastPathComponent()
            .appendingPathComponent("Alma/Chat/ChatView.swift")
        let src = try String(contentsOf: url, encoding: .utf8)
        XCTAssertTrue(src.contains("ChatCollectionView("))
        XCTAssertFalse(src.contains("LazyVStack("), "ChatView must not regress to SwiftUI LazyVStack")
        XCTAssertFalse(src.contains("rescueBlankRows"), "ChatView must not tear down and recreate the list to hide blank rows")
    }
}
