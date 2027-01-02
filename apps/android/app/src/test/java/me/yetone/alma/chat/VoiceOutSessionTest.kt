package me.yetone.alma.chat

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.util.Locale

@OptIn(ExperimentalCoroutinesApi::class)
class VoiceOutSessionTest {
    private val dispatcher = StandardTestDispatcher()

    private class FakeSink(private val inPlacePause: Boolean) : VoiceSink {
        val spoken = mutableListOf<String>()
        var clipGate: CompletableDeferred<Unit>? = null
        var ttsGate: CompletableDeferred<Unit>? = null
        var pausedCalls = 0
        var resumedCalls = 0
        var haltedCalls = 0

        override fun begin(): Boolean = true

        override suspend fun play(audio: ByteArray): Boolean {
            val g = CompletableDeferred<Unit>()
            clipGate = g
            g.await()
            return true
        }

        override suspend fun say(text: String) {
            spoken += text
            val g = CompletableDeferred<Unit>()
            ttsGate = g
            g.await()
        }

        override suspend fun canSay(locale: Locale): Boolean = true

        override fun pause(): Boolean {
            pausedCalls++
            if (!inPlacePause) {
                ttsGate?.complete(Unit)
                ttsGate = null
            }
            return inPlacePause
        }

        override fun resume(): Boolean {
            resumedCalls++
            return true
        }

        override fun halt() {
            haltedCalls++
            clipGate?.complete(Unit)
            clipGate = null
            ttsGate?.complete(Unit)
            ttsGate = null
        }

        override fun end() {}
    }

    @Before
    fun setUp() {
        Dispatchers.setMain(dispatcher)
        VoiceOut.stop()
        VoiceOut.forgetMacFailure()
    }

    @After
    fun tearDown() {
        VoiceOut.stop()
        VoiceOut.sinkOverride = null
        Dispatchers.resetMain()
    }

    @Test
    fun inPlaceClipPauseResumeAndLeaveDoNotInterrupt() = runTest(dispatcher) {
        val sink = FakeSink(inPlacePause = true)
        VoiceOut.sinkOverride = sink
        val source = VoiceSource { byteArrayOf(1, 2, 3) }

        VoiceOut.expectReply("t1", emptyList())
        assertTrue(VoiceOut.isAwaitingReply("t1"))

        val started = VoiceOut.speak(
            id = "m1",
            text = "First sentence. Second sentence.",
            source = source,
            title = "Design Chat",
            threadId = "t1",
            routeKind = "reply",
        )
        assertTrue(started)
        advanceUntilIdle()

        val active = VoiceOut.session
        assertNotNull(active)
        assertEquals("Design Chat", active!!.title)
        assertEquals("t1", active.threadId)
        assertEquals(2, active.chunkCount)
        assertEquals(0, active.chunkIndex)
        assertEquals(VoiceOut.Phase.Speaking, active.phase)

        // Leaving the chat clears pending auto-read wait, but keeps active playback alive.
        VoiceOut.leave("t1")
        assertFalse(VoiceOut.isAwaitingReply("t1"))
        assertEquals(VoiceOut.Phase.Speaking, VoiceOut.phase)
        assertNotNull(VoiceOut.session)

        // Pause in place, then resume.
        VoiceOut.pause()
        assertEquals(VoiceOut.Phase.Paused, VoiceOut.phase)
        assertEquals(VoiceOut.Phase.Paused, VoiceOut.session?.phase)
        assertEquals(1, sink.pausedCalls)

        VoiceOut.resume()
        assertEquals(VoiceOut.Phase.Speaking, VoiceOut.phase)
        assertEquals(1, sink.resumedCalls)

        // Complete chunk 0 -> moves to chunk 1 -> complete chunk 1 -> Idle & session cleared.
        sink.clipGate!!.complete(Unit)
        advanceUntilIdle()
        assertEquals(1, VoiceOut.session?.chunkIndex)

        sink.clipGate!!.complete(Unit)
        advanceUntilIdle()
        assertEquals(VoiceOut.Phase.Idle, VoiceOut.phase)
        assertNull(VoiceOut.session)
    }

    @Test
    fun ttsPauseReplaysInterruptedSentenceOnResume() = runTest(dispatcher) {
        val sink = FakeSink(inPlacePause = false)
        VoiceOut.sinkOverride = sink

        assertTrue(VoiceOut.speak("m2", "One. Two.", source = null, title = "TTS Chat"))
        advanceUntilIdle()
        assertEquals(listOf("One."), sink.spoken)
        assertEquals(0, VoiceOut.session?.chunkIndex)

        VoiceOut.pause()
        advanceUntilIdle()
        assertEquals(VoiceOut.Phase.Paused, VoiceOut.phase)

        VoiceOut.resume()
        advanceUntilIdle()
        // Sentence 0 is replayed instead of skipped.
        assertEquals(listOf("One.", "One."), sink.spoken)
        assertEquals(0, VoiceOut.session?.chunkIndex)

        sink.ttsGate!!.complete(Unit)
        advanceUntilIdle()
        assertEquals(listOf("One.", "One.", "Two."), sink.spoken)
        assertEquals(1, VoiceOut.session?.chunkIndex)

        sink.ttsGate!!.complete(Unit)
        advanceUntilIdle()
        assertEquals(VoiceOut.Phase.Idle, VoiceOut.phase)
        assertNull(VoiceOut.session)
    }
}
