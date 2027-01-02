package me.yetone.alma.threads

import me.yetone.alma.networking.QuotaAccount
import me.yetone.alma.networking.QuotaWindow
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class QuotaGlanceTest {
    private fun acct(
        id: String,
        provider: String,
        balance: String = "",
        vararg windows: QuotaWindow,
    ) = QuotaAccount(id = id, provider = provider, name = provider, balance = balance, windows = windows.toList())

    @Test
    fun picksFallBackToDefaultBestPerVendorWhenPinsEmpty() {
        val list = QuotaGlance.order(
            listOf(
                acct("kimi", "kimi", windows = arrayOf(QuotaWindow("7 days", used = 10.0))),
                acct("bal", "deepseek", balance = "$3.20"),
                acct("cx1", "codex", windows = arrayOf(QuotaWindow("7 days", used = 90.0))),
                acct("cx2", "codex", windows = arrayOf(QuotaWindow("7 days", used = 30.0))),
                acct("agy", "agy-tui", windows = arrayOf(QuotaWindow("Weekly", used = 50.0))),
                acct("cc", "claude", windows = arrayOf(QuotaWindow("5 hours", used = 1.0))),
            ),
        )
        val picks = QuotaGlance.picks(list, emptyList())
        assertEquals(listOf("cc", "cx2", "agy", "kimi"), picks.map { it.key })
        assertEquals(listOf("99%", "70%", "50%", "90%"), picks.map { it.text })
    }

    @Test
    fun picksHonorPinnedAccountsAndMultipleWindowsWithShortTags() {
        val agy = acct(
            "agy:1",
            "agy",
            windows = arrayOf(
                QuotaWindow("5 hours", group = "Gemini", used = 20.0),
                QuotaWindow("Weekly", group = "Claude", used = 95.0),
            ),
        )
        val bal = acct("bal:1", "deepseek", balance = "$5.00")
        val list = QuotaGlance.order(listOf(bal, agy))
        val pins = listOf(
            QuotaGlance.windowPinId("agy:1", agy.windows[0]),
            QuotaGlance.windowPinId("agy:1", agy.windows[1]),
            "bal:1",
        )
        val picks = QuotaGlance.picks(list, pins)
        assertEquals(3, picks.size)
        assertEquals("80%", picks[0].text)
        assertEquals("Gemini 5h", picks[0].tag)
        assertFalse(picks[0].low)
        assertEquals("5%", picks[1].text)
        assertEquals("Claude 7d", picks[1].tag)
        assertTrue(picks[1].low)
        assertEquals("$5.00", picks[2].text)
        assertEquals("", picks[2].tag)
    }

    @Test
    fun picksFallBackToDefaultWhenPinnedAccountIsGone() {
        val cc = acct("cc:1", "claude", windows = arrayOf(QuotaWindow("5 hours", used = 40.0)))
        val picks = QuotaGlance.picks(listOf(cc), listOf("gone:999"))
        assertEquals(1, picks.size)
        assertEquals("cc:1", picks[0].key)
        assertEquals("60%", picks[0].text)
    }
}
