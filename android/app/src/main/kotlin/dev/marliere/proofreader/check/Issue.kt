package dev.marliere.proofreader.check

enum class Kind {
    SPELLING,
    GRAMMAR,
    PUNCTUATION;

    companion object {
        fun of(name: String): Kind = when (name) {
            "grammar" -> GRAMMAR
            "punctuation" -> PUNCTUATION
            else -> SPELLING
        }
    }
}

// One error of a sentence; start and end count UTF-16 code units, as the server and Kotlin strings do.
data class Issue(
    val start: Int,
    val end: Int,
    val original: String,
    val suggestion: String,
    val kind: Kind,
    val reason: String,
)

// Shrinks an issue to the words that change, so the underline and the replacement leave out the words it kept.
fun narrow(issue: Issue): Issue {
    val from = issue.original
    val to = issue.suggestion
    var head = 0
    while (head < from.length && head < to.length && from[head] == to[head]) head++
    while (head > 0 && !from[head - 1].isWhitespace()) head--
    var tail = 0
    while (tail < from.length - head && tail < to.length - head && from[from.length - 1 - tail] == to[to.length - 1 - tail]) tail++
    while (tail > 0 && !from[from.length - tail].isWhitespace()) tail--
    if (head == 0 && tail == 0) return issue
    val original = from.substring(head, from.length - tail)
    if (original.isBlank()) return issue
    return issue.copy(start = issue.start + head, end = issue.end - tail, original = original, suggestion = to.substring(head, to.length - tail))
}
