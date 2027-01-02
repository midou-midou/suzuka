// Foreground service & live window for read-aloud playback (VoiceOut).
//
// Option C vendor routing:
// - Samsung (One UI 7 / 8+): standard MediaSession + Notification.MediaStyle,
//   which Samsung's lock-screen Now Bar natively supports without allowlisting
//   or Developer Options, and also integrates with headset/Bluetooth controls.
// - Other Android devices: Android 16 Live Updates (with determinate
//   Notification.ProgressStyle across sentences, never an indeterminate/blinking
//   bar) + XiaomiFocus island on HyperOS.

package me.yetone.alma.app

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.graphics.drawable.Icon
import android.media.MediaMetadata
import android.media.session.MediaSession
import android.media.session.PlaybackState
import android.os.Build
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import androidx.compose.runtime.snapshotFlow
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.app.ServiceCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.ProcessLifecycleOwner
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch
import me.yetone.alma.R
import me.yetone.alma.chat.VoiceOut
import me.yetone.alma.support.L10n
import me.yetone.alma.support.Log

class VoiceLiveService : Service() {
    private val handler = Handler(Looper.getMainLooper())

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        when (intent?.action) {
            ACTION_TOGGLE_PAUSE -> {
                VoiceOut.togglePause()
                if (!running) stopSelf(startId)
                return START_NOT_STICKY
            }
            ACTION_STOP -> {
                VoiceOut.stop()
                if (!running) stopSelf(startId)
                return START_NOT_STICKY
            }
        }
        val s = current ?: VoiceOut.session
        if (s == null) {
            stopSelf(startId)
            return START_NOT_STICKY
        }
        val useMedia = LiveUpdate.usesMediaSessionForVoice()
        val token = if (useMedia) ensureMediaSession(this, s).sessionToken else null
        val n = notification(this, s, useMediaSession = useMedia, sessionToken = token)
        val type = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK
        } else 0
        runCatching { ServiceCompat.startForeground(this, NOTIFICATION_ID, n, type) }
            .onFailure {
                Log.app.error("voice-live start failed: ${it.message}")
                stopSelf()
                return START_NOT_STICKY
            }
        handler.removeCallbacksAndMessages(null)
        handler.postDelayed({ VoiceOut.stop(); stopSelf() }, MAX_MS)
        return START_NOT_STICKY
    }

    override fun onDestroy() {
        handler.removeCallbacksAndMessages(null)
        running = false
        releaseMediaSession()
        super.onDestroy()
    }

    companion object {
        private const val CHANNEL = "voice-live"
        private const val NOTIFICATION_ID = 7303
        internal const val ACTION_TOGGLE_PAUSE = "me.yetone.alma.VOICE_TOGGLE_PAUSE"
        internal const val ACTION_STOP = "me.yetone.alma.VOICE_STOP"
        private const val MAX_MS = 60L * 60 * 1000

        private var watching = false
        private var running = false
        private var wanted = false
        private var current: VoiceOut.Session? = null
        private var mediaSession: MediaSession? = null

        fun watch(app: AppModel, context: Context) {
            if (watching) return
            watching = true
            val c = context.applicationContext
            XiaomiFocus.ask(c, app.scope)
            app.scope.launch {
                snapshotFlow { VoiceOut.session }.distinctUntilChanged().collect { s ->
                    current = s
                    wanted = s != null
                    if (s == null) {
                        stop(c)
                    } else if (running) {
                        val useMedia = LiveUpdate.usesMediaSessionForVoice()
                        val token = if (useMedia) ensureMediaSession(c, s).sessionToken else null
                        runCatching {
                            NotificationManagerCompat.from(c)
                                .notify(NOTIFICATION_ID, notification(c, s, useMediaSession = useMedia, sessionToken = token))
                        }
                    } else {
                        start(c, s)
                    }
                }
            }
            ProcessLifecycleOwner.get().lifecycle.addObserver(object : androidx.lifecycle.DefaultLifecycleObserver {
                override fun onStart(owner: androidx.lifecycle.LifecycleOwner) {
                    val s = current
                    if (wanted && s != null && !running) start(c, s)
                }
            })
        }

        private fun start(c: Context, s: VoiceOut.Session) {
            if (running) return
            if (!ProcessLifecycleOwner.get().lifecycle.currentState.isAtLeast(Lifecycle.State.STARTED)) {
                val useMedia = LiveUpdate.usesMediaSessionForVoice()
                val token = if (useMedia) ensureMediaSession(c, s).sessionToken else null
                runCatching {
                    NotificationManagerCompat.from(c)
                        .notify(NOTIFICATION_ID, notification(c, s, useMediaSession = useMedia, sessionToken = token))
                }
                return
            }
            runCatching { c.startForegroundService(Intent(c, VoiceLiveService::class.java)) }
                .onSuccess {
                    running = true
                    Log.app.info(
                        "voice-live on (mediaSession=${LiveUpdate.usesMediaSessionForVoice()}, canPromote=${LiveUpdate.canPromote(c)})"
                    )
                }
                .onFailure { Log.app.error("voice-live refused: ${it.message}") }
        }

        private fun stop(c: Context) {
            releaseMediaSession()
            if (running) {
                running = false
                c.stopService(Intent(c, VoiceLiveService::class.java))
            }
            runCatching { NotificationManagerCompat.from(c).cancel(NOTIFICATION_ID) }
        }

        private fun ensureMediaSession(c: Context, s: VoiceOut.Session): MediaSession {
            val ms = mediaSession ?: MediaSession(c, "SuzukaVoiceOut").apply {
                setCallback(object : MediaSession.Callback() {
                    override fun onPlay() { VoiceOut.resume() }
                    override fun onPause() { VoiceOut.pause() }
                    override fun onStop() { VoiceOut.stop() }
                })
                isActive = true
                mediaSession = this
            }
            val meta = MediaMetadata.Builder()
                .putString(MediaMetadata.METADATA_KEY_TITLE, s.title)
                .putString(MediaMetadata.METADATA_KEY_ARTIST, bodyText(s))
                .putString(MediaMetadata.METADATA_KEY_DISPLAY_SUBTITLE, progressLabel(s) ?: statusText(s))
                .apply {
                    if (s.chunkCount > 0) {
                        putLong(MediaMetadata.METADATA_KEY_DURATION, s.chunkCount.toLong() * 1000L)
                    }
                }
                .build()
            ms.setMetadata(meta)
            val pbState = when (s.phase) {
                VoiceOut.Phase.Loading -> PlaybackState.STATE_BUFFERING
                VoiceOut.Phase.Speaking -> PlaybackState.STATE_PLAYING
                VoiceOut.Phase.Paused -> PlaybackState.STATE_PAUSED
                VoiceOut.Phase.Idle -> PlaybackState.STATE_STOPPED
            }
            val actions = PlaybackState.ACTION_PLAY or
                PlaybackState.ACTION_PAUSE or
                PlaybackState.ACTION_PLAY_PAUSE or
                PlaybackState.ACTION_STOP
            val posMs = if (s.chunkCount > 0) {
                (s.chunkIndex.coerceIn(0, s.chunkCount - 1) + 1).toLong() * 1000L
            } else 0L
            ms.setPlaybackState(
                PlaybackState.Builder()
                    .setActions(actions)
                    .setState(pbState, posMs, 0f)
                    .build()
            )
            ms.isActive = true
            return ms
        }

        private fun releaseMediaSession() {
            mediaSession?.let { ms ->
                runCatching { ms.isActive = false }
                runCatching { ms.release() }
            }
            mediaSession = null
        }

        private fun ensureChannel(c: Context) {
            val nm = c.getSystemService(NotificationManager::class.java) ?: return
            if (nm.getNotificationChannel(CHANNEL) == null) {
                nm.createNotificationChannel(
                    NotificationChannel(CHANNEL, L10n.tr("Read Aloud"), NotificationManager.IMPORTANCE_LOW).apply {
                        description = L10n.tr("Shown while Suzuka is reading a reply aloud.")
                        setShowBadge(false)
                    }
                )
            }
        }

        /** Compact status-bar chip text (<= 7 chars). */
        internal fun chip(s: VoiceOut.Session, zh: Boolean = L10n.chinese): String = when (s.phase) {
            VoiceOut.Phase.Paused -> if (zh) "已暂停" else "Paused"
            VoiceOut.Phase.Loading -> if (zh) "朗读中" else "Read"
            VoiceOut.Phase.Speaking -> if (s.chunkCount > 1) "${s.chunkIndex + 1}/${s.chunkCount}" else if (zh) "朗读中" else "Read"
            VoiceOut.Phase.Idle -> if (zh) "朗读" else "Read"
        }

        internal fun progressLabel(s: VoiceOut.Session): String? =
            if (s.chunkCount > 1) "${(s.chunkIndex + 1).coerceIn(1, s.chunkCount)}/${s.chunkCount}" else null

        internal fun statusText(s: VoiceOut.Session, zh: Boolean = L10n.chinese): String = when (s.phase) {
            VoiceOut.Phase.Loading -> if (zh) "正在准备朗读…" else "Preparing speech…"
            VoiceOut.Phase.Paused -> if (zh) "已暂停" else "Paused"
            VoiceOut.Phase.Speaking -> if (zh) "正在朗读…" else "Reading aloud…"
            VoiceOut.Phase.Idle -> ""
        }

        internal fun bodyText(s: VoiceOut.Session, zh: Boolean = L10n.chinese): String = when (s.phase) {
            VoiceOut.Phase.Loading -> statusText(s, zh)
            VoiceOut.Phase.Paused -> listOfNotNull(statusText(s, zh), s.snippet.takeIf { it.isNotEmpty() }).joinToString(" · ")
            VoiceOut.Phase.Speaking -> s.snippet.ifEmpty { statusText(s, zh) }
            VoiceOut.Phase.Idle -> ""
        }

        internal fun notification(
            c: Context,
            s: VoiceOut.Session,
            useMediaSession: Boolean = LiveUpdate.usesMediaSessionForVoice(),
            sessionToken: MediaSession.Token? = mediaSession?.sessionToken,
        ): Notification {
            ensureChannel(c)
            val tapIntent = Intent(c, AlmaActivity::class.java)
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP)
                .let { i ->
                    s.threadId?.let { PushInfo(it, s.routeKind, s.mac).into(i.setAction(PushInfo.ACTION_OPEN)) } ?: i
                }
            val tap = PendingIntent.getActivity(
                c, NOTIFICATION_ID, tapIntent, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
            val toggleIntent = Intent(c, VoiceLiveService::class.java).setAction(ACTION_TOGGLE_PAUSE)
            val togglePi = PendingIntent.getService(
                c, NOTIFICATION_ID + 1, toggleIntent, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
            val stopIntent = Intent(c, VoiceLiveService::class.java).setAction(ACTION_STOP)
            val stopPi = PendingIntent.getService(
                c, NOTIFICATION_ID + 2, stopIntent, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
            val pauseLabel = L10n.tr(if (s.isPaused) "Resume" else "Pause")
            val pauseIcon = if (s.isPaused) R.drawable.ic_media_play else R.drawable.ic_media_pause
            val stopLabel = L10n.tr("Stop")
            val body = bodyText(s)
            val sub = progressLabel(s)

            if (useMediaSession) {
                val style = Notification.MediaStyle().setShowActionsInCompactView(0, 1)
                if (sessionToken != null) style.setMediaSession(sessionToken)
                return Notification.Builder(c, CHANNEL)
                    .setSmallIcon(LiveUpdate.mark(Build.MANUFACTURER))
                    .setContentTitle(s.title)
                    .setContentText(body)
                    .apply { if (sub != null) setSubText(sub) }
                    .setCategory(Notification.CATEGORY_TRANSPORT)
                    .setVisibility(Notification.VISIBILITY_PUBLIC)
                    .setOngoing(true)
                    .setOnlyAlertOnce(true)
                    .setShowWhen(false)
                    .setColor(LiveUpdate.ink(c))
                    .setContentIntent(tap)
                    .addAction(Notification.Action.Builder(Icon.createWithResource(c, pauseIcon), pauseLabel, togglePi).build())
                    .addAction(Notification.Action.Builder(Icon.createWithResource(c, R.drawable.ic_media_stop), stopLabel, stopPi).build())
                    .setStyle(style)
                    .build()
            }

            val chipText = chip(s)
            if (Build.VERSION.SDK_INT >= 36) {
                val b = Notification.Builder(c, CHANNEL)
                    .setSmallIcon(R.drawable.ic_stat_alma)
                    .setContentTitle(s.title)
                    .setContentText(body)
                    .apply { if (sub != null) setSubText(sub) }
                    .setCategory(Notification.CATEGORY_STATUS)
                    .setVisibility(Notification.VISIBILITY_PUBLIC)
                    .setOngoing(true)
                    .setOnlyAlertOnce(true)
                    .setShowWhen(false)
                    .setColor(LiveUpdate.ink(c))
                    .setContentIntent(tap)
                    .addAction(Notification.Action.Builder(Icon.createWithResource(c, pauseIcon), pauseLabel, togglePi).build())
                    .addAction(Notification.Action.Builder(Icon.createWithResource(c, R.drawable.ic_media_stop), stopLabel, stopPi).build())
                if (s.chunkCount > 1 && s.phase != VoiceOut.Phase.Loading) {
                    val progress = (s.chunkIndex + 1).coerceIn(1, s.chunkCount)
                    b.setStyle(
                        Notification.ProgressStyle()
                            .addProgressSegment(Notification.ProgressStyle.Segment(s.chunkCount))
                            .setProgress(progress)
                            .setProgressIndeterminate(false)
                            .setStyledByProgress(true)
                    )
                } else if (body.length > 36) {
                    b.setStyle(Notification.BigTextStyle().bigText(body))
                }
                return XiaomiFocus.paint(c, LiveUpdate.request(b, chipText).build(), chipText, waiting = false)
            }

            val compat = NotificationCompat.Builder(c, CHANNEL)
                .setSmallIcon(R.drawable.ic_stat_alma)
                .setContentTitle(s.title)
                .setContentText(body)
                .setSubText(sub)
                .apply { if (body.length > 36) setStyle(NotificationCompat.BigTextStyle().bigText(body)) }
                .setPriority(NotificationCompat.PRIORITY_LOW)
                .setCategory(NotificationCompat.CATEGORY_STATUS)
                .setVisibility(NotificationCompat.VISIBILITY_PUBLIC)
                .setOngoing(true)
                .setOnlyAlertOnce(true)
                .setSilent(true)
                .setShowWhen(false)
                .setColor(LiveUpdate.ink(c))
                .setContentIntent(tap)
                .addAction(pauseIcon, pauseLabel, togglePi)
                .addAction(R.drawable.ic_media_stop, stopLabel, stopPi)
            return XiaomiFocus.paint(c, LiveUpdate.request(compat, chipText).build(), chipText, waiting = false)
        }
    }
}
