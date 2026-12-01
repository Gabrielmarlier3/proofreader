package dev.marliere.proofreader

import android.os.Build
import android.service.textservice.SpellCheckerService
import android.view.textservice.SentenceSuggestionsInfo
import android.view.textservice.SuggestionsInfo
import android.view.textservice.TextInfo
import dev.marliere.proofreader.bubble.Underlined
import dev.marliere.proofreader.check.Checker
import dev.marliere.proofreader.check.Issue
import dev.marliere.proofreader.check.Kind
import dev.marliere.proofreader.check.apart

private const val WAIT_FOR_SERVER = 10_000L

// Android's spell checker for every app that asks the system one: it underlines what the server finds in each sentence.
class ProofreaderSpellChecker : SpellCheckerService() {
    override fun createSession(): Session = CheckSession()

    private inner class CheckSession : Session() {
        private lateinit var checker: Checker

        override fun onCreate() {
            checker = Checker(Proofreader.shared(this@ProofreaderSpellChecker))
        }

        override fun onGetSuggestions(textInfo: TextInfo, suggestionsLimit: Int): SuggestionsInfo =
            SuggestionsInfo(SuggestionsInfo.RESULT_ATTR_IN_THE_DICTIONARY, emptyArray(), textInfo.cookie, textInfo.sequence)

        override fun onGetSentenceSuggestionsMultiple(textInfos: Array<TextInfo>, suggestionsLimit: Int): Array<SentenceSuggestionsInfo> {
            Health(this@ProofreaderSpellChecker).asked()
            val ready = Setup(this@ProofreaderSpellChecker).ready
            val supported = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) supportedAttributes else 0
            return Array(textInfos.size) { i ->
                val info = textInfos[i]
                val mine = ready && !stepsAside(info.text, Underlined.running, Underlined.blind)
                suggestionsOf(info, if (mine) checker.issues(info.text, WAIT_FOR_SERVER) else emptyList(), supported)
            }
        }
    }

    private fun suggestionsOf(info: TextInfo, issues: List<Issue>, supported: Int): SentenceSuggestionsInfo {
        val kept = apart(issues)
        val infos = kept.map { issue ->
            val words = if (issue.suggestion.isEmpty()) emptyArray() else arrayOf(issue.suggestion)
            SuggestionsInfo(attributesOf(issue, supported), words, info.cookie, info.sequence)
        }
        return SentenceSuggestionsInfo(infos.toTypedArray(), kept.map { it.start }.toIntArray(), kept.map { it.end - it.start }.toIntArray())
    }

    private fun attributesOf(issue: Issue, supported: Int): Int {
        val look = lookOf(issue.kind, Build.VERSION.SDK_INT, supported)
        return if (issue.suggestion.isEmpty()) look else look or SuggestionsInfo.RESULT_ATTR_HAS_RECOMMENDED_SUGGESTIONS
    }
}

// Whether to leave a window to the bubble: it underlines every field it can draw in, so only one it cannot gets the system's underlines.
fun stepsAside(window: String, bubble: Boolean, blind: String?): Boolean {
    if (!bubble) return false
    val head = window.trim().take(30)
    return blind == null || head.isEmpty() || !blind.contains(head)
}

// How an issue is underlined: as grammar where the field tells grammar apart, as a typo elsewhere, since Chrome only takes typos.
fun lookOf(kind: Kind, sdk: Int, supported: Int): Int {
    val grammar = kind != Kind.SPELLING && sdk >= Build.VERSION_CODES.S && supported and SuggestionsInfo.RESULT_ATTR_LOOKS_LIKE_GRAMMAR_ERROR != 0
    return if (grammar) SuggestionsInfo.RESULT_ATTR_LOOKS_LIKE_GRAMMAR_ERROR else SuggestionsInfo.RESULT_ATTR_LOOKS_LIKE_TYPO
}
