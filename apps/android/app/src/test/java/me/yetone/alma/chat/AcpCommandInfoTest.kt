package me.yetone.alma.chat

import me.yetone.alma.support.JsonValue
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class AcpCommandInfoTest {
    @Test fun parsesNameDescriptionAndHint() {
        val raw = JsonValue.parse("""{"name":"plan","description":"  Plan\n  before executing ","input":{"hint":"goal"}}""")
        val cmd = AcpCommandInfo.from(raw)!!
        assertEquals("plan", cmd.name)
        assertEquals("Plan before executing", cmd.description)
        assertEquals("goal", cmd.hint)
        assertEquals("/plan <goal>", cmd.displayTitle)
        assertEquals("Plan before executing", cmd.subtitle)
    }

    @Test fun parsesCommandWithoutHint() {
        val raw = JsonValue.parse("""{"name":"compact","description":""}""")
        val cmd = AcpCommandInfo.from(raw)!!
        assertEquals("compact", cmd.name)
        assertNull(cmd.hint)
        assertEquals("/compact", cmd.displayTitle)
        assertNull(cmd.subtitle)
    }

    @Test fun rejectsBlankName() {
        assertNull(AcpCommandInfo.from(JsonValue.parse("""{"name":"   ","description":"x"}""")))
    }
}
