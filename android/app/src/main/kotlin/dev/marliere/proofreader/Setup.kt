package dev.marliere.proofreader

import android.content.Context
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import android.net.NetworkInfo
import dev.marliere.proofreader.check.CheckClient
import dev.marliere.proofreader.check.CheckResult
import dev.marliere.proofreader.check.Shared
import java.util.Locale

// The server address and access key, kept in the app's private preferences.
class Setup(context: Context) {
    private val prefs = context.applicationContext.getSharedPreferences("setup", Context.MODE_PRIVATE)

    val serverUrl: String get() = prefs.getString("server_url", "").orEmpty()
    val accessKey: String get() = prefs.getString("access_key", "").orEmpty()
    val ready: Boolean get() = serverUrl.isNotEmpty() && accessKey.isNotEmpty()

    fun save(serverUrl: String, accessKey: String) {
        prefs.edit().putString("server_url", serverUrl).putString("access_key", accessKey).apply()
    }
}

// The checks of the whole app: one cache and one pair of threads for the spell checker and the text menu.
object Proofreader {
    @Volatile
    private var shared: Shared? = null

    fun shared(context: Context): Shared {
        val app = context.applicationContext
        return shared ?: synchronized(this) { shared ?: Shared({ sentences -> fetch(app, sentences) }).also { shared = it } }
    }

    // Forgets, here and on the server, a sentence whose fix the person turned down, so the next check asks claude again.
    fun forget(context: Context, sentence: String, original: String) {
        shared(context).checks.remove(sentence)
        val setup = Setup(context)
        if (!setup.ready) return
        kotlin.concurrent.thread { CheckClient(setup.serverUrl, setup.accessKey).forget(sentence, reasonLocale(), original) }
    }

    // The language the reasons are written in: Portuguese on a Portuguese phone, English otherwise.
    fun reasonLocale(): String = if (Locale.getDefault().language == "pt") "pt-BR" else "en"

    private fun fetch(context: Context, sentences: List<String>): CheckResult {
        val setup = Setup(context)
        if (!setup.ready) return CheckResult.Failed("not_configured")
        val checked = CheckClient(setup.serverUrl, setup.accessKey).check(sentences, reasonLocale())
        val result = if (checked is CheckResult.Failed && (checked.error == "offline" || checked.error == "dns") && blocked(context)) CheckResult.Failed("blocked") else checked
        Health(context).answered(if (result is CheckResult.Failed) result.error else "ok", vpnOn(context))
        return result
    }

    private fun vpnOn(context: Context): Boolean {
        val connectivity = context.getSystemService(ConnectivityManager::class.java) ?: return false
        return connectivity.getNetworkCapabilities(connectivity.activeNetwork)?.hasTransport(NetworkCapabilities.TRANSPORT_VPN) == true
    }

    // Says whether Android is keeping this app off the network, as it may do to apps in the background or under Data Saver.
    @Suppress("DEPRECATION")
    private fun blocked(context: Context): Boolean {
        val connectivity = context.getSystemService(ConnectivityManager::class.java) ?: return false
        if (connectivity.activeNetworkInfo?.detailedState == NetworkInfo.DetailedState.BLOCKED) return true
        return connectivity.restrictBackgroundStatus == ConnectivityManager.RESTRICT_BACKGROUND_STATUS_ENABLED
    }
}
