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

    @Test
    fun appliesOneIssueAndMovesTheOnesAfterIt() {
        val issues = listOf(issue("Ja", "Já"), issue("ja", "já", 3), issue("ninguem", "ninguém"), issue("oque", "o que"))
        val applied = applyOne(text, issues[3], issues)!!
        assertEquals("Ja mandei email, ja reclamei no site e ninguem sabe o que aconteceu.", applied.text)
        assertEquals(issues.take(3), applied.rest)
        val next = applyOne(applied.text, applied.rest[2], applied.rest)!!
        assertEquals("Ja mandei email, ja reclamei no site e ninguém sabe o que aconteceu.", next.text)
        val third = applyOne(next.text, next.rest[0], next.rest)!!
        assertEquals("Já mandei email, ja reclamei no site e ninguém sabe o que aconteceu.", third.text)
        assertEquals("ja", third.text.substring(third.rest[0].start, third.rest[0].end))
    }

    @Test
    fun applyingOneShiftsLaterIssuesByTheChangeInLength() {
        val oque = issue("oque", "o que")
        val ninguem = issue("ninguem", "ninguém")
        val wordier = Issue(ninguem.start, ninguem.end, "ninguem", "nenhuma pessoa", Kind.GRAMMAR, "r")
        val applied = applyOne(text, wordier, listOf(wordier, oque))!!
        assertEquals("oque", applied.text.substring(applied.rest[0].start, applied.rest[0].end))
        assertEquals(ninguem.start, applyOne(text, issue("Ja", "Já"), listOf(ninguem))!!.rest[0].start)
    }

    @Test
    fun applyingOneDropsTheIssuesItOverlaps() {
        val wide = Issue(0, 9, "Ja mandei", "Já enviei", Kind.GRAMMAR, "r")
        val applied = applyOne(text, wide, listOf(wide, issue("Ja", "Já"), issue("ja", "já", 3)))!!
        assertEquals(1, applied.rest.size)
        assertEquals("ja", applied.text.substring(applied.rest[0].start, applied.rest[0].end))
    }

    @Test
    fun applyingOneToATextThatChangedGivesNothing() {
        val ninguem = issue("ninguem", "ninguém")
        assertEquals(null, applyOne(text.replace("ninguem", "alguém"), ninguem, listOf(ninguem)))
        assertEquals(null, applyOne("curto", ninguem, listOf(ninguem)))
    }

    @Test
    fun keepsTheOpenIssueWhenNewOnesArrive() {
        val ja = issue("ja", "já", 3)
        val ninguem = issue("ninguem", "ninguém")
        val oque = issue("oque", "o que")
        assertEquals(1, keepOpen(listOf(issue("Ja", "Já"), ninguem, oque), ninguem))
        assertEquals(2, keepOpen(listOf(issue("Ja", "Já"), ja, ninguem, oque), ninguem))
    }

    @Test
    fun movesToTheNextIssueWhenTheOpenOneIsGone() {
        val ninguem = issue("ninguem", "ninguém")
        val oque = issue("oque", "o que")
        assertEquals(1, keepOpen(listOf(issue("Ja", "Já"), oque), ninguem))
        assertEquals(0, keepOpen(listOf(issue("Ja", "Já")), ninguem))
        assertEquals(0, keepOpen(emptyList(), ninguem))
        assertEquals(0, keepOpen(listOf(oque), null))
    }
}
