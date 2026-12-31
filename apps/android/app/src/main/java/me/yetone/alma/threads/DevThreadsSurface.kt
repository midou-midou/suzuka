// ALMA_DEV_SCREEN=threads: the chat list of a made-up computer with a few
// chats. ALMA_DEV_LAYOUT picks its layout.

package me.yetone.alma.threads

import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import me.yetone.alma.app.AppModel
import me.yetone.alma.chat.ChatThread
import me.yetone.alma.support.JsonValue
import java.time.Instant

@Composable
internal fun DevThreadsSurface(app: AppModel) {
    remember {
        fun chat(id: String, title: String, minutes: Long) = ChatThread.from(JsonValue.of(
            "id" to id, "title" to title,
            "createdAt" to Instant.now().minusSeconds(minutes * 60 + 600).toString(),
            "updatedAt" to Instant.now().minusSeconds(minutes * 60).toString(),
        ))
        app.devSeedThreads(
            listOfNotNull(
                chat("c1", "Plan the weekend trip", 12), chat("c2", "Why the build got slower", 55),
                chat("c3", "Tidy the photo folders", 60 * 26),
            ),
            emptyList(),
        )
        true
    }
    ThreadsView(app)
}
