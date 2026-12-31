import SwiftUI
import UIKit
import XCTest
@testable import Alma

/// Alma's home → Chats → a chat. Left waiting on the reply with the phone
/// locked, the reader tapped the reply's notification: it named the chat
/// already open, and the stack became that one chat over home, so Back
/// skipped the Chats list (TestFlight 1.69).
@MainActor
final class BackKeepsChatListTests: XCTestCase {
    func testStackForAPageAlreadyOpen() {
        XCTAssertEqual(ThreadsView.stack(["t0", "t1"], landingOn: "t1"), ["t0", "t1"])
        XCTAssertEqual(ThreadsView.stack(["t0", "t1", "t2"], landingOn: "t1"), ["t0", "t1"])
        XCTAssertNil(ThreadsView.stack(["t0", "t1"], landingOn: "t2"))
        XCTAssertNil(ThreadsView.stack([], landingOn: "t1"))
    }
}
