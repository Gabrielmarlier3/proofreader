package dev.marliere.proofreader

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Intent
import android.os.Bundle
import android.widget.Toast
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.draw.clip
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.marliere.proofreader.check.Around
import dev.marliere.proofreader.check.CheckResult
import dev.marliere.proofreader.check.Checker
import dev.marliere.proofreader.check.Issue
import dev.marliere.proofreader.check.Kind
import dev.marliere.proofreader.check.applyIssues
import dev.marliere.proofreader.check.around
import dev.marliere.proofreader.check.splitSentences
import dev.marliere.proofreader.ui.Dot
import dev.marliere.proofreader.ui.Glyph
import dev.marliere.proofreader.ui.GlyphButton
import dev.marliere.proofreader.ui.GlyphIcon
import dev.marliere.proofreader.ui.LocalPalette
import dev.marliere.proofreader.ui.Palette
import dev.marliere.proofreader.ui.PrimaryButton
import dev.marliere.proofreader.ui.ProofreaderTheme
import dev.marliere.proofreader.ui.SecondaryButton
import kotlin.concurrent.thread

private const val WAIT_FOR_EVERYTHING = 60_000L

private sealed interface Load {
    data object Checking : Load
    data object Unconfigured : Load
    data class Failed(val error: String, val resetsAt: String?) : Load
    data object Ready : Load
}

private enum class Choice { PENDING, APPLIED, IGNORED }

private class Row(val issue: Issue, choice: Choice = Choice.PENDING) {
    var choice by mutableStateOf(choice)
}

// "Proofreader" in the menu of selected text: the list of every correction, giving the app the fixed text back.
class FixActivity : ComponentActivity() {
    private lateinit var text: String
    private var readOnly = false
    private var load by mutableStateOf<Load>(Load.Checking)
    private val rows = mutableStateListOf<Row>()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        text = intent.getCharSequenceExtra(Intent.EXTRA_PROCESS_TEXT)?.toString().orEmpty()
        readOnly = intent.getBooleanExtra(Intent.EXTRA_PROCESS_TEXT_READONLY, false)
        setContent { ProofreaderTheme { FixScreen() } }
        check()
    }

    private fun check() {
        if (!Setup(this).ready) {
            load = Load.Unconfigured
            return
        }
        load = Load.Checking
        val shared = Proofreader.shared(this)
        shared.retryNow()
        thread {
            val found = Checker(shared).issues(text, WAIT_FOR_EVERYTHING, everything = true)
            val failure = shared.lastFailure
            runOnUiThread {
                rows.clear()
                rows.addAll(found.sortedBy { it.start }.map { Row(it) })
                load = if (found.isEmpty() && failure != null) Load.Failed(failure.error, failure.resetsAt) else Load.Ready
            }
        }
    }

    // Gives the app the fixed text and copies it too, since some apps, Chrome among them, drop the selection the text would replace.
    private fun finishWith(applied: List<Issue>) {
        if (applied.isEmpty()) {
            setResult(RESULT_CANCELED)
            finish()
            return
        }
        val fixed = applyIssues(text, applied)
        getSystemService(ClipboardManager::class.java).setPrimaryClip(ClipData.newPlainText(getString(R.string.app_name), fixed))
        Toast.makeText(this, if (readOnly) R.string.fix_copied else R.string.fix_applied, Toast.LENGTH_LONG).show()
        if (readOnly) setResult(RESULT_CANCELED) else setResult(RESULT_OK, Intent().putExtra(Intent.EXTRA_PROCESS_TEXT, fixed))
        finish()
    }

    private fun applied(): List<Issue> = rows.filter { it.choice == Choice.APPLIED }.map { it.issue }

    private fun choose(row: Row, choice: Choice) {
        row.choice = choice
        if (choice == Choice.IGNORED) {
            val issue = row.issue
            splitSentences(text).firstOrNull { issue.start >= it.start && issue.end <= it.start + it.text.length }?.let {
                Proofreader.forget(this, it.text, issue.original)
            }
        }
        if (rows.none { it.choice == Choice.PENDING }) finishWith(applied())
    }

    @Composable
    private fun FixScreen() {
        val palette = LocalPalette.current
        Box(Modifier.fillMaxSize().clickable(interactionSource = null, indication = null) { finish() }, contentAlignment = Alignment.BottomCenter) {
            Column(
                Modifier
                    .fillMaxWidth()
                    .fillMaxHeight(0.85f)
                    .clip(RoundedCornerShape(topStart = 16.dp, topEnd = 16.dp))
                    .background(palette.page)
                    .clickable(interactionSource = null, indication = null) {}
                    .navigationBarsPadding(),
            ) {
                Sheet(palette)
            }
        }
    }

    @Composable
    private fun Sheet(palette: Palette) {
        Column(Modifier.fillMaxSize()) {
            when (val state = load) {
                Load.Checking -> Message(palette, title = stringResource(R.string.fix_checking), text = null, busy = true)
                Load.Unconfigured -> Message(palette, stringResource(R.string.fix_setup_title), stringResource(R.string.fix_setup_text), good = false) {
                    PrimaryButton(stringResource(R.string.fix_open_settings), { startActivity(Intent(this@FixActivity, SettingsActivity::class.java)); finish() })
                }
                is Load.Failed -> Message(palette, stringResource(R.string.fix_failed_title), errorText(this@FixActivity, state.error, state.resetsAt), good = false) {
                    SecondaryButton(stringResource(R.string.fix_retry), { check() })
                }
                Load.Ready -> if (rows.isEmpty()) {
                    Message(palette, stringResource(R.string.fix_clean_title), stringResource(R.string.fix_clean_text)) {
                        SecondaryButton(stringResource(R.string.fix_close), { finish() })
                    }
                } else {
                    List(palette)
                }
            }
        }
    }

    @Composable
    private fun List(palette: Palette) {
        val pending = rows.filter { it.choice == Choice.PENDING }
        Column(Modifier.fillMaxWidth().background(palette.surface).padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(pluralStringResource(R.plurals.fix_title, pending.size, pending.size), color = palette.text, fontSize = 18.sp, fontWeight = FontWeight.SemiBold, modifier = Modifier.weight(1f))
                GlyphButton(Glyph.CLOSE, stringResource(R.string.fix_close), filled = false) { finish() }
            }
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                PrimaryButton(stringResource(if (readOnly) R.string.fix_copy_all else R.string.fix_apply_all), {
                    rows.filter { it.choice == Choice.PENDING }.forEach { it.choice = Choice.APPLIED }
                    finishWith(applied())
                }, Modifier.weight(1f), Glyph.CHECK)
                if (applied().isNotEmpty()) SecondaryButton(stringResource(R.string.fix_done), { finishWith(applied()) })
            }
        }
        HorizontalDivider(color = palette.line)
        LazyColumn(Modifier.fillMaxSize()) {
            items(pending, key = { "${it.issue.start}:${it.issue.original}" }) { row ->
                IssueRow(palette, row)
                HorizontalDivider(color = palette.soft)
            }
        }
    }

    @Composable
    private fun IssueRow(palette: Palette, row: Row) {
        val issue = row.issue
        val context = around(text, issue.start, issue.end)
        Row(Modifier.fillMaxWidth().background(palette.surface).padding(start = 16.dp, end = 12.dp, top = 12.dp, bottom = 12.dp), verticalAlignment = Alignment.Top) {
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Dot(kindColor(palette, issue.kind))
                    Spacer(Modifier.width(8.dp))
                    Text(stringResource(kindLabel(issue.kind)), color = palette.muted, fontSize = 12.sp, fontWeight = FontWeight.SemiBold)
                }
                Text(
                    fixPreview(palette, context, issue, stringResource(R.string.fix_remove)),
                    color = palette.text,
                    fontSize = 15.sp,
                    lineHeight = 21.sp,
                )
                if (issue.reason.isNotBlank()) Text(issue.reason, color = palette.muted, fontSize = 13.sp, lineHeight = 18.sp)
            }
            Spacer(Modifier.width(8.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                GlyphButton(Glyph.CHECK, stringResource(R.string.fix_apply_one, issue.suggestion), filled = true) { choose(row, Choice.APPLIED) }
                GlyphButton(Glyph.CLOSE, stringResource(R.string.fix_ignore_one, issue.original), filled = false) { choose(row, Choice.IGNORED) }
            }
        }
    }

    @Composable
    private fun Message(palette: Palette, title: String, text: String?, busy: Boolean = false, good: Boolean = true, action: (@Composable () -> Unit)? = null) {
        Box(Modifier.fillMaxSize().padding(32.dp), contentAlignment = Alignment.Center) {
            Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(10.dp)) {
                when {
                    busy -> CircularProgressIndicator(color = palette.accent)
                    good -> GlyphIcon(Glyph.CHECK, palette.ok, 32.dp)
                    else -> GlyphIcon(Glyph.CLOSE, palette.warn, 32.dp)
                }
                Text(title, color = palette.text, fontSize = 17.sp, fontWeight = FontWeight.SemiBold)
                if (text != null) Text(text, color = palette.muted, fontSize = 14.sp)
                if (action != null) {
                    Spacer(Modifier.height(4.dp))
                    action()
                }
            }
        }
    }
}

// The words around an issue with the original struck through and the suggestion after it.
fun fixPreview(palette: Palette, context: Around, issue: Issue, remove: String): AnnotatedString = buildAnnotatedString {
    withStyle(SpanStyle(color = palette.muted)) { append(context.before) }
    withStyle(SpanStyle(color = palette.del, textDecoration = TextDecoration.LineThrough)) { append(issue.original) }
    append(" ")
    withStyle(SpanStyle(color = palette.ins, fontWeight = FontWeight.SemiBold)) { append(issue.suggestion.ifEmpty { remove }) }
    withStyle(SpanStyle(color = palette.muted)) { append(context.after) }
}

fun kindColor(palette: Palette, kind: Kind) = when (kind) {
    Kind.SPELLING -> palette.spelling
    Kind.GRAMMAR -> palette.grammar
    Kind.PUNCTUATION -> palette.punctuation
}

fun kindLabel(kind: Kind) = when (kind) {
    Kind.SPELLING -> R.string.kind_spelling
    Kind.GRAMMAR -> R.string.kind_grammar
    Kind.PUNCTUATION -> R.string.kind_punctuation
}

// Describes a failed check in the phone's language.
fun errorText(context: android.content.Context, error: String, resetsAt: String? = null): String {
    val id = when (error) {
        "offline" -> R.string.error_offline
        "dns" -> R.string.error_dns
        "blocked" -> R.string.error_blocked
        "unauthorized" -> R.string.error_unauthorized
        "rate_limited" -> R.string.error_rate_limited
        "subscription_limit" -> R.string.error_subscription_limit
        "billing_guard" -> R.string.error_billing_guard
        "not_configured" -> R.string.fix_setup_text
        else -> R.string.error_check_failed
    }
    val text = context.getString(id)
    val at = resetsAt?.let { runCatching { java.time.Instant.parse(it) }.getOrNull() } ?: return text
    val time = java.time.format.DateTimeFormatter.ofLocalizedTime(java.time.format.FormatStyle.SHORT).withZone(java.time.ZoneId.systemDefault()).format(at)
    return context.getString(R.string.error_resets, text, time)
}

