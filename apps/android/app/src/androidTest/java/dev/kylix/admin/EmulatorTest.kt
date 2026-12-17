package dev.kylix.admin

import android.content.Intent
import android.widget.EditText
import androidx.test.platform.app.InstrumentationRegistry
import androidx.test.uiautomator.By
import androidx.test.uiautomator.UiDevice
import androidx.test.uiautomator.UiObject2
import androidx.test.uiautomator.Until
import org.junit.Assert.assertEquals
import org.junit.Test

/** Run on an empty emulator with the local demo server running. */
class EmulatorTest {
    private val instrumentation = InstrumentationRegistry.getInstrumentation()
    private val device = UiDevice.getInstance(instrumentation)
    private val context = instrumentation.targetContext

    private fun field(id: String): UiObject2 =
        device.wait(Until.findObject(By.res(context.packageName, id)), 15000)
            ?: error("Missing view $id")

    @Test
    fun loginAndLogout() {
        val activity = instrumentation.startActivitySync(Intent(context, MainActivity::class.java).apply {
            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK)
        })
        assertEquals("http://10.0.2.2:8090", field("server").text)
        assertEquals("admin", field("username").text)
        field("password").text = "Admin@123"
        field("login").click()
        field("logout").click()
        field("login")
        // Android exposes the hint as accessibility text when an EditText is empty.
        instrumentation.runOnMainSync {
            assertEquals("", activity.findViewById<EditText>(R.id.password).text.toString())
        }
    }
}
