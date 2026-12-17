package dev.kylix.vocab

import android.content.Context
import android.content.Intent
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

    private fun expect(id: String, value: String) {
        val selector = By.res(context.packageName, id).text(value)
        check(device.wait(Until.hasObject(selector), 15000)) { "Expected $id to show $value" }
    }

    @Test
    fun browseMarkAndReview() {
        val prefs = context.getSharedPreferences("vocab", Context.MODE_PRIVATE)
        val known = prefs.getString("known", null)
        check(known.isNullOrEmpty()) { "Use a fresh test emulator without saved progress" }
        context.startActivity(Intent(context, MainActivity::class.java).apply {
            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TASK)
        })
        assertEquals("http://10.0.2.2:8091", field("server").text)
        expect("cardEn", "apple")
        field("btnNext").click()
        expect("cardEn", "book")
        try {
            field("btnKnown").click()
            expect("progress", "全部 · 还剩 5 / 6")
            expect("message", "已认识")
            field("btnReview").click()
            expect("progress", "复习 · 还剩 5 / 6")
            expect("cardEn", "water")
        } finally {
            check(prefs.edit().putString("known", known).commit())
        }
    }
}
