package dev.marliere.proofreader.check

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Test
import java.util.Locale

class SentencesTest {
    private val pt = Locale.forLanguageTag("pt-BR")

    @Test
    fun splitsEachLineInSentencesWithTheirOffsetsInTheWholeText() {
        val text = "Linha sem ponto final\n  Eu vou na praia amanha.  Depois a gente voltamos"
        val sentences = splitSentences(text, pt)
        assertEquals(
            listOf(
                Sentence("Linha sem ponto final", 0, false),
                Sentence("Eu vou na praia amanha.", 24, true),
                Sentence("Depois a gente voltamos", 49, false),
            ),
            sentences,
        )
        for (sentence in sentences) assertEquals(sentence.text, text.substring(sentence.start, sentence.start + sentence.text.length))
    }

    @Test
    fun keepsATitleAShortSentenceAndAQuoteWithTheSentenceTheyBelongTo() {
        assertEquals(listOf("O Sr. Silva chegou às 3.5 h.", "Tudo bem com você?"), splitSentences("O Sr. Silva chegou às 3.5 h. Tudo bem com você?", pt).map { it.text })
        assertEquals(listOf(Sentence("Oi!!! Tudo bem por aí?", 0, true), Sentence("Sim.", 23, false)), splitSentences("Oi!!! Tudo bem por aí? Sim.", pt))
        assertFalse(splitSentences("Falei com o Dr.", pt).last().closed)
    }

    @Test
    fun skipsWhatIsNotWorthChecking() {
        assertFalse(worthChecking("  "))
        assertFalse(worthChecking("123 456"))
        assertFalse(worthChecking("a".repeat(2001)))
    }
}
