package dev.marliere.proofreader.check

private const val CONTEXT_WORDS = 3

data class Around(val before: String, val after: String)

data class Applied(val text: String, val rest: List<Issue>)

// The few words before and after an issue, as the list shows them, with an ellipsis where the text goes on.
fun around(text: String, start: Int, end: Int, words: Int = CONTEXT_WORDS): Around {
    val left = text.substring(0, start).substringAfterLast('\n')
    val right = text.substring(end).substringBefore('\n')
    val before = Regex("(?:\\S+\\s+){0,$words}\\S*$").find(left)?.value.orEmpty()
    val after = Regex("^\\S*(?:\\s+\\S+){0,$words}").find(right)?.value.orEmpty()
    return Around(
        before = if (before.length < left.trimStart().length) "…$before" else before,
        after = if (after.length < right.trimEnd().length) "$after…" else after,
    )
}

// The issues in the order of the text, leaving out any that overlaps one before it.
fun apart(issues: List<Issue>): List<Issue> {
    val kept = mutableListOf<Issue>()
    for (issue in issues.sortedBy { it.start }) if (kept.lastOrNull()?.let { issue.start < it.end } != true) kept += issue
    return kept
}

// Applies issues to a text from its end to its start, so each one leaves the offsets of the next alone, and skips overlaps.
fun applyIssues(text: String, issues: List<Issue>): String {
    return apart(issues).asReversed().fold(text) { current, issue ->
        if (current.substring(issue.start, issue.end) != issue.original) current else current.substring(0, issue.start) + issue.suggestion + current.substring(issue.end)
    }
}

// Applies one issue and moves the others after it by the change in length, dropping those it overlaps; null when the text no longer has it.
fun applyOne(text: String, issue: Issue, others: List<Issue>): Applied? {
    if (issue.end > text.length || text.substring(issue.start, issue.end) != issue.original) return null
    val shift = issue.suggestion.length - (issue.end - issue.start)
    val rest = others
        .filter { it != issue && (it.end <= issue.start || it.start >= issue.end) }
        .map { if (it.start >= issue.end) it.copy(start = it.start + shift, end = it.end + shift) else it }
    return Applied(text.substring(0, issue.start) + issue.suggestion + text.substring(issue.end), rest)
}

// Which issue to show after the list changes: the same one if it is still there, or else the first one after where it was.
fun keepOpen(issues: List<Issue>, open: Issue?): Int {
    if (open == null || issues.isEmpty()) return 0
    val same = issues.indexOfFirst { it.start == open.start && it.end == open.end && it.original == open.original }
    if (same >= 0) return same
    val after = issues.indexOfFirst { it.start >= open.start }
    return if (after >= 0) after else issues.lastIndex
}
