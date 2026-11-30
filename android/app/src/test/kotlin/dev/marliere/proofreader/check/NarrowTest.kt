package dev.marliere.proofreader.check

import org.junit.Assert.assertEquals
import org.junit.Assert.assertSame
import org.junit.Test

class NarrowTest {
    private fun issue(start: Int, end: Int, original: String, suggestion: String) = Issue(start, end, original, suggestion, Kind.GRAMMAR, "r")

    @Test
    fun keepsOnlyTheWordsThatChange() {
        assertEquals(issue(14, 22, "voltamos", "voltou"), narrow(issue(6, 22, "a gente voltamos", "a gente voltou")))
        assertEquals(issue(9, 15, "estava", "estavam"), narrow(issue(0, 15, "os dados estava", "os dados estavam")))
        assertEquals(issue(0, 8, "o menino", "os meninos"), narrow(issue(0, 14, "o menino feliz", "os meninos feliz")))
    }

    @Test
    fun leavesAloneAnIssueWhoseWordsAllChange() {
        val whole = issue(0, 27, "por que eu precisava compra", "porque eu precisava comprar")
        assertSame(whole, narrow(whole))
        val punctuation = issue(2, 12, "relatório,", "relatório")
        assertSame(punctuation, narrow(punctuation))
    }
}
