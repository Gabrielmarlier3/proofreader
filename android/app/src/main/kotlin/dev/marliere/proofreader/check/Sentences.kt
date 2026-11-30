package dev.marliere.proofreader.check

import java.text.BreakIterator
import java.util.Locale

private const val SHORTEST_SENTENCE = 3
private const val LONGEST_SENTENCE = 2000
private val titles = setOf("sr", "sra", "srta", "dr", "dra", "prof", "profa", "av", "ex", "obs", "pág", "p", "nº", "mr", "mrs", "ms", "st")
private val ending = Regex("[.!?…]+[\"'”’)\\]»]*$")
private val lastWord = Regex("\\S+$")
private val letters = Regex("\\p{L}{2}")

data class Sentence(val text: String, val start: Int, val closed: Boolean)

// Says whether a sentence reads as finished: it ends in a terminator, not after a title such as "Sr.", and has a few words.
fun finished(text: String): Boolean {
    if (!ending.containsMatchIn(text) || text.trim().split(Regex("\\s+")).size < SHORTEST_SENTENCE) return false
    val last = lastWord.find(text)?.value ?: return false
    return !(last.endsWith(".") && last.trimEnd('.').lowercase(Locale.ROOT) in titles)
}

fun worthChecking(text: String): Boolean = text.trim().length >= 3 && text.length <= LONGEST_SENTENCE && letters.containsMatchIn(text)

// Splits a text in sentences, the unit that is checked and cached; a short or unfinished one joins the sentence after it.
fun splitSentences(text: String, locale: Locale = Locale.getDefault()): List<Sentence> {
    val sentences = mutableListOf<Sentence>()
    var lineStart = 0
    for (line in text.split('\n')) {
        val iterator = BreakIterator.getSentenceInstance(locale)
        iterator.setText(line)
        val parts = mutableListOf<Sentence>()
        var from = iterator.first()
        var to = iterator.next()
        while (to != BreakIterator.DONE) {
            val segment = line.substring(from, to)
            val trimmed = segment.trim()
            if (trimmed.isNotEmpty()) {
                val offset = from + segment.length - segment.trimStart().length
                val previous = parts.lastOrNull()
                if (previous != null && !previous.closed) {
                    val joined = line.substring(previous.start, offset + trimmed.length)
                    parts[parts.size - 1] = Sentence(joined, previous.start, finished(joined))
                } else {
                    parts.add(Sentence(trimmed, offset, finished(trimmed)))
                }
            }
            from = to
            to = iterator.next()
        }
        parts.mapTo(sentences) { it.copy(start = lineStart + it.start) }
        lineStart += line.length + 1
    }
    return sentences
}
