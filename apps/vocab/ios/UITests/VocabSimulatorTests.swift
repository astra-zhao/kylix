import XCTest

final class VocabSimulatorTests: XCTestCase {
    @MainActor func testCards() throws {
        let app = XCUIApplication()
        continueAfterFailure = false
        app.launch()
        XCTAssertTrue(app.staticTexts["apple"].waitForExistence(timeout: 12))
        XCTAssertEqual(app.textFields.firstMatch.value as? String, "http://127.0.0.1:8091")
        app.buttons["下一张"].tap()
        XCTAssertTrue(app.staticTexts["book"].waitForExistence(timeout: 5))
    }
}
