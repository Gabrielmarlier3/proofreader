package dev.marliere.proofreader.check

import org.junit.Assert.assertEquals
import org.junit.Test

class FixTest {
    private val text = "Ja mandei email, ja reclamei no site e ninguem sabe oque aconteceu."
    private fun issue(original: String, suggestion: String, from: Int = 0): Issue {
        val at = text.indexOf(original, from)
        return Issue(at, at + original.length, original, suggestion, Kind.SPELLING, "r")
    }

    @Test
    fun showsUpToThreeWordsOnEachSide() {
        val ninguem = issue("ninguem", "ninguém")
        assertEquals(Around("…no site e ", " sabe oque aconteceu."), around(text, ninguem.start, ninguem.end))
        assertEquals(Around("", " mandei email, ja…"), around(text, 0, 2))
    }

    @Test
    fun appliesEveryIssueFromTheEndSoTheOffsetsStayRight() {
        val issues = listOf(issue("Ja", "Já"), issue("ja", "já", 3), issue("ninguem", "ninguém"), issue("oque", "o que"))
        assertEquals("Já mandei email, já reclamei no site e ninguém sabe o que aconteceu.", applyIssues(text, issues))
        assertEquals("Já mandei email, ja reclamei no site e ninguem sabe o que aconteceu.", applyIssues(text, listOf(issues[3], issues[0])))
    }

    @Test
    fun skipsAnIssueThatOverlapsOneBeforeIt() {
        val wide = Issue(0, 9, "Ja mandei", "Já enviei", Kind.GRAMMAR, "r")
        assertEquals("Já enviei email, ja reclamei no site e ninguem sabe oque aconteceu.", applyIssues(text, listOf(wide, issue("Ja", "Já"))))
    }
}
