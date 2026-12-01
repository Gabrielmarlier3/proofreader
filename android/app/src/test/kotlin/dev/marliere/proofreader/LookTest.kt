package dev.marliere.proofreader

import android.view.textservice.SuggestionsInfo
import dev.marliere.proofreader.check.Kind
import org.junit.Assert.assertEquals
import org.junit.Test

class LookTest {
    private val typo = SuggestionsInfo.RESULT_ATTR_LOOKS_LIKE_TYPO
    private val grammar = SuggestionsInfo.RESULT_ATTR_LOOKS_LIKE_GRAMMAR_ERROR
    private val chrome = SuggestionsInfo.RESULT_ATTR_IN_THE_DICTIONARY or typo or SuggestionsInfo.RESULT_ATTR_HAS_RECOMMENDED_SUGGESTIONS

    @Test
    fun underlinesGrammarAsGrammarWhereTheFieldTellsItApart() {
        assertEquals(grammar, lookOf(Kind.GRAMMAR, 37, chrome or grammar))
        assertEquals(grammar, lookOf(Kind.PUNCTUATION, 31, grammar))
    }

    @Test
    fun underlinesGrammarAsATypoWhereTheFieldOnlyTakesTypos() {
        assertEquals(typo, lookOf(Kind.GRAMMAR, 37, chrome))
        assertEquals(typo, lookOf(Kind.GRAMMAR, 29, 0))
    }

    @Test
    fun underlinesSpellingAsATypo() {
        assertEquals(typo, lookOf(Kind.SPELLING, 37, chrome or grammar))
    }

    @Test
    fun leavesTheUnderlinesToTheBubbleWhereItCanDraw() {
        assertEquals(false, stepsAside("A gente voltou cedo.", bubble = false, blind = null))
        assertEquals(true, stepsAside("A gente voltou cedo.", bubble = true, blind = null))
        assertEquals(true, stepsAside("A gente voltou cedo.", bubble = true, blind = "Outro campo qualquer."))
        assertEquals(false, stepsAside("A gente voltou cedo.", bubble = true, blind = "A gente voltou cedo. Tudo certo"))
    }
}
