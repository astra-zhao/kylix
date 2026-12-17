import XCTest

final class AdminSimulatorTests: XCTestCase {
    @MainActor func testLocalLogin() throws {
        let app = XCUIApplication()
        continueAfterFailure = false
        app.launch()
        let pw = app.secureTextFields.firstMatch
        XCTAssertTrue(pw.waitForExistence(timeout: 12))
        // Never send the demo password to a previously configured server.
        XCTAssertEqual(app.textFields.firstMatch.value as? String, "http://127.0.0.1:8090")
        pw.tap()
        pw.typeText("Admin@123")
        app.buttons["Sign in"].tap()
        let logout = app.buttons["Sign out"]
        XCTAssertTrue(logout.waitForExistence(timeout: 12))
        // iOS may offer to save the demo login. Decline only that prompt.
        let prompt = app.sheets.matching(NSPredicate(
            format: "label IN %@", ["保存密码？", "Save Password?"]
        )).firstMatch
        if prompt.waitForExistence(timeout: 3) {
            let later = prompt.buttons.matching(NSPredicate(
                format: "label IN %@", ["以后", "稍后", "Not Now", "Later"]
            )).firstMatch
            XCTAssertTrue(later.waitForExistence(timeout: 3))
            later.tap()
        }
        XCTAssertTrue(logout.wait(for: \.isHittable, toEqual: true, timeout: 5))
        logout.tap()
        XCTAssertTrue(app.buttons["Sign in"].waitForExistence(timeout: 10))
    }
}
