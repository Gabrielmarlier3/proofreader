package dev.marliere.proofreader

import android.Manifest
import android.accessibilityservice.AccessibilityServiceInfo
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.PowerManager
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.view.accessibility.AccessibilityManager
import android.view.textservice.TextServicesManager
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import dev.marliere.proofreader.check.Answers
import dev.marliere.proofreader.check.CheckClient
import dev.marliere.proofreader.check.CheckResult
import dev.marliere.proofreader.ui.Glyph
import dev.marliere.proofreader.ui.GlyphIcon
import dev.marliere.proofreader.ui.LocalPalette
import dev.marliere.proofreader.ui.Palette
import dev.marliere.proofreader.ui.PrimaryButton
import dev.marliere.proofreader.ui.ProofreaderTheme
import dev.marliere.proofreader.ui.SecondaryButton
import java.net.URI
import kotlin.concurrent.thread

private const val SPELL_CHECKER_SETTING = "selected_spell_checker"

private sealed interface Result {
    data object None : Result
    data object Testing : Result
    data object Saved : Result
    data object Connected : Result
    data class Problem(val text: String) : Result
}

// The app's own screen: the server to check through, and whether Android uses Proofreader as its spell checker.
class SettingsActivity : ComponentActivity() {
    private var active by mutableStateOf(false)
    private var health by mutableStateOf(HealthState(null, null, null, null))
    private var unrestricted by mutableStateOf(false)
    private var bubbleOn by mutableStateOf(false)
    private var answers by mutableStateOf<Answers?>(null)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        lifecycle.addObserver(LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_RESUME) {
                active = isActive()
                health = Health(this).state()
                unrestricted = getSystemService(PowerManager::class.java)?.isIgnoringBatteryOptimizations(packageName) == true
                loadAnswers()
                bubbleOn = getSystemService(AccessibilityManager::class.java)
                    ?.getEnabledAccessibilityServiceList(AccessibilityServiceInfo.FEEDBACK_ALL_MASK)
                    ?.any { it.resolveInfo.serviceInfo.packageName == packageName } == true
            }
        })
        setContent { ProofreaderTheme { SettingsScreen() } }
    }

    private val ownChecker get() = "$packageName/.${ProofreaderSpellChecker::class.java.simpleName}"

    private fun isActive(): Boolean {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            return getSystemService(TextServicesManager::class.java)?.currentSpellCheckerInfo?.packageName == packageName
        }
        return Settings.Secure.getString(contentResolver, SPELL_CHECKER_SETTING)?.startsWith("$packageName/") == true
    }

    private val canSelect get() = checkSelfPermission(Manifest.permission.WRITE_SECURE_SETTINGS) == PackageManager.PERMISSION_GRANTED

    // Makes Proofreader the system spell checker, clearing the choice first so Android binds it afresh.
    private fun select() {
        Settings.Secure.putString(contentResolver, SPELL_CHECKER_SETTING, "")
        Settings.Secure.putString(contentResolver, SPELL_CHECKER_SETTING, ownChecker)
        Settings.Secure.putInt(contentResolver, "spell_checker_enabled", 1)
        active = isActive()
    }

    @Composable
    private fun SettingsScreen() {
        val palette = LocalPalette.current
        Column(
            Modifier.fillMaxSize().background(palette.page).safeDrawingPadding().verticalScroll(rememberScrollState()).padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp),
        ) {
            Header(palette)
            ServerCard(palette)
            CheckerCard(palette)
            BubbleCard(palette)
            BackgroundCard(palette)
            HealthCard(palette)
            HowCard(palette)
        }
    }

    @Composable
    private fun Header(palette: Palette) {
        Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(horizontal = 4.dp, vertical = 8.dp)) {
            Box(Modifier.size(44.dp).clip(RoundedCornerShape(12.dp)).background(palette.logo), contentAlignment = Alignment.Center) {
                Image(painterResource(R.drawable.ic_mark), contentDescription = null, modifier = Modifier.size(26.dp))
            }
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f)) {
                Text(stringResource(R.string.app_name), color = palette.text, fontSize = 20.sp, fontWeight = FontWeight.SemiBold)
                Text(stringResource(R.string.tagline), color = palette.muted, fontSize = 13.sp)
            }
        }
    }

    @Composable
    private fun Panel(palette: Palette, title: String, content: @Composable () -> Unit) {
        Column(
            Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(palette.surface).border(1.dp, palette.line, RoundedCornerShape(14.dp)).padding(18.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Text(title, color = palette.text, fontSize = 16.sp, fontWeight = FontWeight.SemiBold)
            content()
        }
    }

    @Composable
    private fun ServerCard(palette: Palette) {
        val setup = remember { Setup(this) }
        var address by remember { mutableStateOf(setup.serverUrl) }
        var key by remember { mutableStateOf(setup.accessKey) }
        var shown by remember { mutableStateOf(false) }
        var result by remember { mutableStateOf<Result>(Result.None) }
        val colors = OutlinedTextFieldDefaults.colors(
            focusedBorderColor = palette.accent, unfocusedBorderColor = palette.line, focusedTextColor = palette.text, unfocusedTextColor = palette.text,
            focusedLabelColor = palette.accent, unfocusedLabelColor = palette.muted, cursorColor = palette.accent,
        )

        fun save(): Boolean {
            val origin = originOf(address)
            if (origin == null) {
                result = Result.Problem(getString(if (BuildConfig.DEBUG) R.string.settings_address_debug else R.string.settings_address_https))
                return false
            }
            if (key.isBlank()) {
                result = Result.Problem(getString(R.string.settings_key_missing))
                return false
            }
            address = origin
            setup.save(origin, key.trim())
            Proofreader.shared(this).retryNow()
            return true
        }

        Panel(palette, stringResource(R.string.settings_server)) {
            Text(stringResource(R.string.settings_server_hint), color = palette.muted, fontSize = 13.sp)
            OutlinedTextField(
                value = address, onValueChange = { address = it }, singleLine = true, colors = colors,
                label = { Text(stringResource(R.string.settings_address)) }, placeholder = { Text("https://server:8443") },
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, autoCorrectEnabled = false),
                modifier = Modifier.fillMaxWidth(),
            )
            OutlinedTextField(
                value = key, onValueChange = { key = it }, singleLine = true, colors = colors,
                label = { Text(stringResource(R.string.settings_key)) },
                visualTransformation = if (shown) VisualTransformation.None else PasswordVisualTransformation(),
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password, autoCorrectEnabled = false),
                trailingIcon = {
                    Text(
                        stringResource(if (shown) R.string.settings_hide else R.string.settings_show),
                        color = palette.link, fontSize = 13.sp, fontWeight = FontWeight.SemiBold,
                        modifier = Modifier.clip(RoundedCornerShape(6.dp)).clickable { shown = !shown }.padding(8.dp),
                    )
                },
                modifier = Modifier.fillMaxWidth(),
            )
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                PrimaryButton(stringResource(R.string.settings_save), { if (save()) result = Result.Saved }, Modifier.weight(1f))
                SecondaryButton(stringResource(R.string.settings_test), {
                    if (!save()) return@SecondaryButton
                    result = Result.Testing
                    val client = CheckClient(setup.serverUrl, setup.accessKey)
                    val sample = getString(R.string.settings_test_text)
                    thread {
                        val answer = client.check(listOf(sample), Proofreader.reasonLocale())
                        runOnUiThread {
                            result = if (answer is CheckResult.Failed) Result.Problem(errorText(this@SettingsActivity, answer.error, answer.resetsAt)) else Result.Connected
                        }
                    }
                })
            }
            when (val shownResult = result) {
                Result.None -> {}
                Result.Testing -> Text(stringResource(R.string.settings_testing), color = palette.muted, fontSize = 13.sp)
                Result.Saved -> Line(palette, good = true, stringResource(R.string.settings_saved))
                Result.Connected -> Line(palette, good = true, stringResource(R.string.settings_connected))
                is Result.Problem -> Line(palette, good = false, shownResult.text)
            }
        }
    }

    @Composable
    private fun CheckerCard(palette: Palette) {
        Panel(palette, stringResource(R.string.settings_checker)) {
            Line(palette, good = active, stringResource(if (active) R.string.settings_checker_on else R.string.settings_checker_off))
            if (!active) {
                if (canSelect) {
                    PrimaryButton(stringResource(R.string.settings_checker_select), { select() }, Modifier.fillMaxWidth())
                } else {
                    Text(stringResource(R.string.settings_checker_adb), color = palette.muted, fontSize = 13.sp)
                    Text(
                        "adb shell pm grant $packageName android.permission.WRITE_SECURE_SETTINGS",
                        color = palette.text, fontSize = 12.sp, fontFamily = FontFamily.Monospace,
                        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(8.dp)).background(palette.kbd).padding(10.dp),
                    )
                }
            }
        }
    }

    @Composable
    private fun BubbleCard(palette: Palette) {
        Panel(palette, stringResource(R.string.bubble_title)) {
            Line(palette, good = bubbleOn, stringResource(if (bubbleOn) R.string.bubble_on else R.string.bubble_off))
            Text(stringResource(R.string.bubble_privacy), color = palette.muted, fontSize = 13.sp)
            if (!bubbleOn) {
                PrimaryButton(stringResource(R.string.bubble_open), { startActivity(Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS)) }, Modifier.fillMaxWidth())
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) Text(stringResource(R.string.bubble_restricted), color = palette.muted, fontSize = 13.sp)
            }
        }
    }

    // Asks Android, with its own dialog, to let the spell checker reach the server while other apps are on screen.
    @android.annotation.SuppressLint("BatteryLife")
    private fun allowBackground() {
        startActivity(Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, Uri.parse("package:$packageName")))
    }

    @Composable
    private fun BackgroundCard(palette: Palette) {
        Panel(palette, stringResource(R.string.background_title)) {
            Line(palette, good = unrestricted, stringResource(if (unrestricted) R.string.background_on else R.string.background_off))
            if (!unrestricted) PrimaryButton(stringResource(R.string.background_allow), { allowBackground() }, Modifier.fillMaxWidth())
        }
    }

    private fun loadAnswers() {
        val setup = Setup(this)
        if (!setup.ready) return
        thread {
            val got = CheckClient(setup.serverUrl, setup.accessKey).answers()
            runOnUiThread { answers = got }
        }
    }

    // How long ago something happened, to go in the middle of a sentence.
    private fun ago(at: Long): String {
        val now = System.currentTimeMillis()
        if (now - at < android.text.format.DateUtils.MINUTE_IN_MILLIS) return getString(R.string.health_just_now)
        return android.text.format.DateUtils.getRelativeTimeSpanString(at, now, android.text.format.DateUtils.MINUTE_IN_MILLIS).toString().replaceFirstChar { it.lowercase() }
    }

    @Composable
    private fun HealthCard(palette: Palette) {
        val state = health
        Panel(palette, stringResource(R.string.health_title)) {
            val asked = state.askedAt
            if (asked == null) Line(palette, good = false, stringResource(R.string.health_never_asked))
            else Line(palette, good = true, stringResource(R.string.health_asked, ago(asked)))
            val answeredAt = state.answeredAt
            when {
                answeredAt == null -> Line(palette, good = false, stringResource(R.string.health_never_answered))
                state.answer == "ok" -> Line(palette, good = true, stringResource(R.string.health_answered_ok, ago(answeredAt)))
                else -> Line(palette, good = false, stringResource(R.string.health_answered_failed, ago(answeredAt), errorText(this@SettingsActivity, state.answer.orEmpty())))
            }
            when (state.vpn) {
                true -> Line(palette, good = true, stringResource(R.string.health_vpn_on))
                false -> Line(palette, good = false, stringResource(R.string.health_vpn_off))
                null -> {}
            }
            answers?.takeIf { it.memory + it.model > 0 }?.let { week ->
                val total = week.memory + week.model
                Line(palette, good = true, stringResource(R.string.health_memory, week.memory * 100 / total, week.memory, total))
            }
        }
    }

    @Composable
    private fun HowCard(palette: Palette) {
        Panel(palette, stringResource(R.string.settings_how)) {
            Text(stringResource(R.string.settings_how_underline), color = palette.muted, fontSize = 13.sp)
            Text(stringResource(R.string.settings_how_bubble), color = palette.muted, fontSize = 13.sp)
            Text(stringResource(R.string.settings_how_menu), color = palette.muted, fontSize = 13.sp)
            Text(stringResource(R.string.settings_about, BuildConfig.VERSION_NAME), color = palette.muted, fontSize = 12.sp)
        }
    }

    @Composable
    private fun Line(palette: Palette, good: Boolean, text: String) {
        Row(verticalAlignment = Alignment.Top) {
            Box(Modifier.size(22.dp).clip(RoundedCornerShape(50)).background(if (good) palette.okBg else palette.warnBg), contentAlignment = Alignment.Center) {
                GlyphIcon(if (good) Glyph.CHECK else Glyph.CLOSE, if (good) palette.ok else palette.warn, 14.dp)
            }
            Spacer(Modifier.width(8.dp))
            Text(text, color = if (good) palette.text else palette.warn, fontSize = 13.sp, modifier = Modifier.padding(top = 2.dp))
        }
    }
}

// Keeps only the origin of an address the app may reach: HTTPS, or the loopback in debug builds for tests through adb reverse.
fun originOf(value: String): String? {
    val uri = runCatching { URI(value.trim()) }.getOrNull() ?: return null
    val host = uri.host ?: return null
    val allowed = uri.scheme == "https" || (BuildConfig.DEBUG && uri.scheme == "http" && host == "127.0.0.1")
    if (!allowed) return null
    return if (uri.port == -1) "${uri.scheme}://$host" else "${uri.scheme}://$host:${uri.port}"
}
