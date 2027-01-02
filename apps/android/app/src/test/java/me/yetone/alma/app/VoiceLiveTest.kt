package me.yetone.alma.app

import me.yetone.alma.chat.VoiceOut
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class VoiceLiveTest {
    private fun session(
        phase: VoiceOut.Phase = VoiceOut.Phase.Speaking,
        chunkIndex: Int = 1,
        chunkCount: Int = 5,
        snippet: String = "这是一段测试朗读内容",
    ) = VoiceOut.Session(
        id = "m1",
        title = "产品设计讨论",
        threadId = "t1",
        chunkIndex = chunkIndex,
        chunkCount = chunkCount,
        snippet = snippet,
        phase = phase,
    )

    @Test
    fun chipFitsPillWidthAcrossStates() {
        assertEquals("朗读中", VoiceLiveService.chip(session(VoiceOut.Phase.Loading), zh = true))
        assertEquals("Read", VoiceLiveService.chip(session(VoiceOut.Phase.Loading), zh = false))
        assertEquals("2/5", VoiceLiveService.chip(session(VoiceOut.Phase.Speaking, 1, 5), zh = true))
        assertEquals("2/5", VoiceLiveService.chip(session(VoiceOut.Phase.Speaking, 1, 5), zh = false))
        assertEquals("朗读中", VoiceLiveService.chip(session(VoiceOut.Phase.Speaking, 0, 1), zh = true))
        assertEquals("已暂停", VoiceLiveService.chip(session(VoiceOut.Phase.Paused), zh = true))
        assertEquals("Paused", VoiceLiveService.chip(session(VoiceOut.Phase.Paused), zh = false))

        for (phase in VoiceOut.Phase.entries) {
            assertTrue(VoiceLiveService.chip(session(phase), zh = false).length <= 7)
            assertTrue(VoiceLiveService.chip(session(phase), zh = true).length <= 4)
        }
    }

    @Test
    fun progressAndBodyReflectCurrentPhase() {
        assertEquals("2/5", VoiceLiveService.progressLabel(session(chunkIndex = 1, chunkCount = 5)))
        assertNull(VoiceLiveService.progressLabel(session(chunkIndex = 0, chunkCount = 1)))

        assertEquals("正在准备朗读…", VoiceLiveService.bodyText(session(VoiceOut.Phase.Loading), zh = true))
        assertEquals("这是一段测试朗读内容", VoiceLiveService.bodyText(session(VoiceOut.Phase.Speaking), zh = true))
        assertEquals("已暂停 · 这是一段测试朗读内容", VoiceLiveService.bodyText(session(VoiceOut.Phase.Paused), zh = true))
    }
}
