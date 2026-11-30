package dev.marliere.proofreader.check

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.util.Collections
import java.util.concurrent.CountDownLatch
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

class CheckerTest {
    private val asked: MutableList<List<String>> = Collections.synchronizedList(mutableListOf())

    private fun answer(sentences: List<String>): CheckResult {
        asked += sentences
        return CheckResult.Ok(sentences.map { s ->
            val at = s.indexOf("amanha")
            if (at == -1) emptyList() else listOf(Issue(at, at + 6, "amanha", "amanhã", Kind.SPELLING, "Leva til."))
        })
    }

    @Test
    fun waitsOnFinishedSentencesAndChecksTheOneBeingTypedAfterThePause() {
        val checker = Checker(Shared({ answer(it) }), pause = 100)
        val text = "Eu vou na praia amanha. Depois a gente volta amanha"
        val first = checker.issues(text, wait = 2_000)
        assertEquals(listOf(listOf("Eu vou na praia amanha.")), asked)
        assertEquals(listOf(16), first.map { it.start })
        Thread.sleep(400)
        assertEquals(listOf("Depois a gente volta amanha"), asked.last())
        val again = checker.issues(text, wait = 2_000)
        assertEquals(listOf(16, text.lastIndexOf("amanha")), again.map { it.start })
        assertEquals(2, asked.size)
    }

    @Test
    fun aSlowServerFillsTheCacheForTheNextRequest() {
        val gate = CountDownLatch(1)
        val checker = Checker(Shared({ gate.await(5, TimeUnit.SECONDS); answer(it) }))
        val text = "Eu vou na praia amanha. Tudo certo por aqui."
        assertTrue(checker.issues(text, wait = 100).isEmpty())
        gate.countDown()
        Thread.sleep(300)
        assertEquals(listOf(16), checker.issues(text, wait = 100).map { it.start })
        assertEquals(1, asked.size)
    }

    @Test
    fun aServerThatRefusedIsLeftAloneForHalfAMinute() {
        var calls = 0
        var clock = 0L
        val shared = Shared({ calls++; CheckResult.Failed("unauthorized") }, now = { clock })
        val checker = Checker(shared)
        checker.issues("Eu vou na praia amanha. Tudo certo por aqui.", wait = 1_000)
        clock = 29_000
        checker.issues("Outra frase bem diferente agora.", wait = 1_000)
        assertEquals(1, calls)
        clock = 31_000
        checker.issues("Mais uma frase diferente aqui.", wait = 1_000)
        assertEquals(2, calls)
        assertEquals("unauthorized", shared.lastFailure?.error)
    }

    @Test
    fun aNetworkThatWasDownIsTriedAgainSoon() {
        var calls = 0
        var clock = 0L
        var down = true
        val shared = Shared({ s -> calls++; if (down) CheckResult.Failed("dns") else answer(s) }, now = { clock })
        val checker = Checker(shared)
        checker.issues("Eu vou na praia amanha. Tudo certo por aqui.", wait = 1_000)
        clock = 3_000
        checker.issues("Eu vou na praia amanha. Tudo certo por aqui.", wait = 1_000)
        assertEquals(1, calls)
        down = false
        clock = 6_000
        val found = checker.issues("Eu vou na praia amanha. Tudo certo por aqui.", wait = 1_000)
        assertEquals(2, calls)
        assertEquals(listOf(16), found.map { it.start })
    }

    @Test
    fun aWindowThatStartsMidSentenceUsesTheWholeSentence() {
        val checker = Checker(Shared({ answer(it) }))
        checker.issues("Ontem eu fui na praia amanha com os amigos. Depois", wait = 2_000)
        val cut = checker.issues("praia amanha com os amigos. Depois a gente volta amanha. E", wait = 2_000)
        assertEquals(listOf(6, 49), cut.map { it.start })
        assertEquals(listOf(listOf("Ontem eu fui na praia amanha com os amigos."), listOf("Depois a gente volta amanha.")), asked)
        val short = checker.issues("amigos. Depois a gente volta amanha. E", wait = 2_000)
        assertEquals(listOf(29), short.map { it.start })
        assertEquals(2, asked.size)
    }

    @Test
    fun theSentenceBeingTypedShowsWhatACloseVersionOfItFound() {
        val checker = Checker(Shared({ answer(it) }), pause = 50)
        checker.issues("Tudo certo por aqui. Volto amanha cedo", wait = 2_000)
        Thread.sleep(300)
        val longer = checker.issues("Tudo certo por aqui. Volto amanha cedo pra casa", wait = 2_000)
        assertEquals(listOf(27), longer.map { it.start })
        checker.issues("Agora outra frase. Depois a gente chega amanha.", wait = 2_000)
        val withoutPeriod = checker.issues("Agora outra frase. Depois a gente chega amanha", wait = 2_000)
        assertEquals(listOf(40), withoutPeriod.map { it.start })
    }

    @Test
    fun aNewRequestCancelsTheCheckWaitingForThePause() {
        val gate = CountDownLatch(1)
        val shared = Shared({ s -> if (s.any { it.startsWith("Primeira") }) gate.await(2, TimeUnit.SECONDS); answer(s) })
        val checker = Checker(shared, pause = 100)
        checker.issues("Depois a gente volta", wait = 50)
        Thread.sleep(20)
        Thread { Thread.sleep(250); gate.countDown() }.start()
        checker.issues("Primeira frase pronta aqui. Depois a gente volta cedo", wait = 1_000)
        Thread.sleep(400)
        assertTrue(asked.none { it == listOf("Depois a gente volta") })
    }

    @Test
    fun takingASuggestionAsksTheServerNothing() {
        val checker = Checker(Shared({ s ->
            asked += s
            CheckResult.Ok(s.map { listOf(Issue(9, 15, "amanha", "amanhã", Kind.SPELLING, "r"), Issue(26, 33, "ninguem", "ninguém", Kind.SPELLING, "r")) })
        }))
        checker.issues("Eu volto amanha cedo, mas ninguem viu.", wait = 2_000)
        val once = checker.issues("Eu volto amanhã cedo, mas ninguem viu.", wait = 2_000)
        assertEquals(listOf(26), once.map { it.start })
        val twice = checker.issues("Eu volto amanhã cedo, mas ninguém viu.", wait = 2_000)
        assertTrue(twice.isEmpty())
        assertEquals(1, asked.size)
    }

    @Test
    fun aSentenceCheckedBeforeItsPeriodIsNotAskedAgain() {
        val checker = Checker(Shared({ answer(it) }), pause = 30)
        checker.issues("Eu vou na praia amanha com os amigos", wait = 2_000)
        Thread.sleep(200)
        val finished = checker.issues("Eu vou na praia amanha com os amigos. Depois", wait = 2_000)
        assertEquals(listOf(16), finished.map { it.start })
        assertEquals(listOf(listOf("Eu vou na praia amanha com os amigos")), asked)
    }

    @Test
    fun aFinishedSentenceWaitsOnItsVersionWithoutPeriodAlreadyOnItsWay() {
        val gate = CountDownLatch(1)
        val checker = Checker(Shared({ s -> gate.await(2, TimeUnit.SECONDS); answer(s) }), pause = 10)
        checker.issues("Eu vou na praia amanha com os amigos", wait = 50)
        Thread.sleep(100)
        Thread { Thread.sleep(200); gate.countDown() }.start()
        val finished = checker.issues("Eu vou na praia amanha com os amigos. Depois", wait = 2_000)
        assertEquals(listOf(16), finished.map { it.start })
        assertEquals(1, asked.size)
    }

    @Test
    fun aRequestThatThrowsBecomesAFailureInsteadOfVanishing() {
        val shared = Shared({ throw SecurityException("no permission") })
        val found = Checker(shared).issues("Eu vou na praia amanha. Tudo certo por aqui.", wait = 1_000)
        assertTrue(found.isEmpty())
        assertEquals("check_failed", shared.lastFailure?.error)
    }

    @Test
    fun everythingChecksTheLastSentenceToo() {
        val checker = Checker(Shared({ answer(it) }))
        val found = checker.issues("Tudo certo. Volto amanha cedo", wait = 2_000, everything = true)
        assertEquals(listOf("Tudo certo. Volto amanha cedo"), asked.single())
        assertEquals(listOf(18), found.map { it.start })
    }

    @Test
    fun asksTwoSentencesAtATimeNearestTheCursorFirst() {
        val checker = Checker(Shared({ answer(it) }, workers = Executors.newSingleThreadExecutor()))
        val text = "Primeira frase aqui. Segunda frase aqui. Terceira frase aqui. Quarta frase aqui."
        checker.issues(text, wait = 2_000, everything = true, caret = text.length)
        assertEquals(listOf(listOf("Quarta frase aqui.", "Terceira frase aqui."), listOf("Segunda frase aqui.", "Primeira frase aqui.")), asked)
    }

    @Test
    fun showsWhatArrivedWhileTheRestIsStillOnItsWay() {
        val gate = CountDownLatch(1)
        val first = CountDownLatch(1)
        val all = CountDownLatch(2)
        val shared = Shared({ s -> if (s.any { it.startsWith("Depois") }) gate.await(5, TimeUnit.SECONDS); answer(s) })
        shared.onChecked { first.countDown(); all.countDown() }
        val checker = Checker(shared)
        val text = "Eu vou na praia amanha. Volto cedo para casa. Depois janto amanha. E durmo cedo hoje."
        checker.issues(text, wait = 0, everything = true, caret = 0)
        assertTrue(first.await(2, TimeUnit.SECONDS))
        val (early, partway) = checker.cached(text)
        assertEquals(listOf(16), early.map { it.start })
        assertEquals(Progress(done = 2, total = 4, waiting = true), partway)
        gate.countDown()
        assertTrue(all.await(2, TimeUnit.SECONDS))
        val (late, done) = checker.cached(text)
        assertEquals(listOf(16, text.lastIndexOf("amanha")), late.map { it.start })
        assertEquals(Progress(done = 4, total = 4, waiting = false), done)
    }

    @Test
    fun learnsWhatAFixLeavesEvenWhereTooManyIssuesToPrecompute() {
        val words = listOf("aa", "bb", "cc", "dd", "ee", "ff", "gg")
        val sentence = words.joinToString(" ") + "."
        val shared = Shared({ s -> CheckResult.Ok(s.map { words.map { w -> val at = it.indexOf(w); Issue(at, at + 2, w, w.uppercase(), Kind.SPELLING, "r") } }) })
        val checker = Checker(shared)
        val found = checker.issues(sentence, wait = 2_000, everything = true)
        assertEquals(7, found.size)
        val fixed = applyOne(sentence, found[0], found)!!.text
        assertTrue(checker.cached(fixed).first.isEmpty())
        checker.learn(sentence, listOf(found[0]))
        val (left, progress) = checker.cached(fixed)
        assertEquals(words.drop(1), left.map { it.original })
        assertTrue(progress.complete)
    }
}
