package dev.marliere.proofreader

import android.os.Build
import android.service.textservice.SpellCheckerService
import android.view.textservice.SentenceSuggestionsInfo
import android.view.textservice.SuggestionsInfo
import android.view.textservice.TextInfo
import dev.marliere.proofreader.check.Checker
import dev.marliere.proofreader.check.Issue
import dev.marliere.proofreader.check.Kind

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
            return Array(textInfos.size) { i ->
                val info = textInfos[i]
                suggestionsOf(info, if (ready) checker.issues(info.text, WAIT_FOR_SERVER) else emptyList())
            }
        }
    }

    private fun suggestionsOf(info: TextInfo, issues: List<Issue>): SentenceSuggestionsInfo {
        val kept = mutableListOf<Issue>()
        for (issue in issues.sortedBy { it.start }) if (kept.lastOrNull()?.let { issue.start < it.end } != true) kept += issue
        val infos = kept.map { issue ->
            val words = if (issue.suggestion.isEmpty()) emptyArray() else arrayOf(issue.suggestion)
            SuggestionsInfo(attributesOf(issue), words, info.cookie, info.sequence)
        }
        return SentenceSuggestionsInfo(infos.toTypedArray(), kept.map { it.start }.toIntArray(), kept.map { it.end - it.start }.toIntArray())
    }

    private fun attributesOf(issue: Issue): Int {
        val grammar = issue.kind != Kind.SPELLING && Build.VERSION.SDK_INT >= Build.VERSION_CODES.S
        val look = if (grammar) SuggestionsInfo.RESULT_ATTR_LOOKS_LIKE_GRAMMAR_ERROR else SuggestionsInfo.RESULT_ATTR_LOOKS_LIKE_TYPO
        return if (issue.suggestion.isEmpty()) look else look or SuggestionsInfo.RESULT_ATTR_HAS_RECOMMENDED_SUGGESTIONS
    }
}
