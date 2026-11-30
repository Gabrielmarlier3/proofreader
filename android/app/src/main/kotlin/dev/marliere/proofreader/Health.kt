package dev.marliere.proofreader

import android.content.Context
import android.content.SharedPreferences

private const val ASKED_EVERY = 2_000L

data class HealthState(val askedAt: Long?, val answeredAt: Long?, val answer: String?, val vpn: Boolean?)

// When Android last asked the spell checker and how the server last answered, kept without any of the text, for the settings screen.
class Health(private val prefs: SharedPreferences, private val now: () -> Long = System::currentTimeMillis) {
    constructor(context: Context) : this(context.applicationContext.getSharedPreferences("health", Context.MODE_PRIVATE))

    fun asked() {
        val at = now()
        if (!prefs.contains("asked_at") || at - prefs.getLong("asked_at", 0L) >= ASKED_EVERY) prefs.edit().putLong("asked_at", at).apply()
    }

    fun answered(answer: String, vpn: Boolean) {
        prefs.edit().putLong("answered_at", now()).putString("answer", answer).putBoolean("vpn", vpn).apply()
    }

    fun state(): HealthState = HealthState(
        askedAt = prefs.getLong("asked_at", 0L).takeIf { it > 0 },
        answeredAt = prefs.getLong("answered_at", 0L).takeIf { it > 0 },
        answer = prefs.getString("answer", null),
        vpn = if (prefs.contains("vpn")) prefs.getBoolean("vpn", false) else null,
    )
}
