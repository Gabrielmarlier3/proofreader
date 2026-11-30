package dev.marliere.proofreader.check

import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.ExecutionException
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors
import java.util.concurrent.Future
import java.util.concurrent.FutureTask
import java.util.concurrent.ScheduledExecutorService
import java.util.concurrent.ScheduledFuture
import java.util.concurrent.TimeUnit
import java.util.concurrent.TimeoutException

private const val SENTENCES_PER_REQUEST = 2
private val ending = Regex("[.!?…]+[\"'”’)\\]»]*$")
private val firstBreak = Regex("[.!?…]+[\"'”’)\\]»]*\\s+")
private const val CHARS_PER_REQUEST = 1500
private const val DERIVED_DEPTH = 4
private val networkFailures = setOf("offline", "dns", "blocked")
private const val DERIVED_ISSUES = 6

// What every checker of the app shares: the cache, the threads that talk to the server and the pause after a failure.
class Shared(
    private val fetch: (List<String>) -> CheckResult,
    val checks: Checks = Checks(),
    private val workers: ExecutorService = Executors.newFixedThreadPool(3),
    val timer: ScheduledExecutorService = Executors.newSingleThreadScheduledExecutor(),
    private val retryAfter: Long = 30_000,
    private val retryNetworkAfter: Long = 5_000,
    private val now: () -> Long = System::currentTimeMillis,
) {
    private val inflight = ConcurrentHashMap<String, Future<*>>()
    private val listeners = CopyOnWriteArrayList<() -> Unit>()

    @Volatile
    private var pausedUntil = 0L

    @Volatile
    var lastFailure: CheckResult.Failed? = null
        private set

    // Calls back on a worker thread after every answer or failure of the server, for views that show results as they arrive.
    fun onChecked(listener: () -> Unit) {
        listeners += listener
    }

    fun offChecked(listener: () -> Unit) {
        listeners -= listener
    }

    // What is on its way for a sentence, to wait on it instead of asking again.
    fun pending(sentence: String): Future<*>? = inflight[sentence]

    // Forgets a recent failure, for a check the person asked for or a server just set up.
    fun retryNow() {
        pausedUntil = 0
    }

    // Starts checking the sentences neither known nor on their way, unless the server failed a moment ago, and returns what to wait for.
    fun request(sentences: List<String>): List<Future<*>> {
        val waiting = sentences.mapNotNull { inflight[it] }.toMutableList()
        val missing = sentences.distinct().filter { !checks.has(it) && !inflight.containsKey(it) }
        if (missing.isEmpty() || now() < pausedUntil) return waiting
        for (batch in batches(missing)) {
            val task = FutureTask({ run(batch) }, Unit)
            batch.forEach { inflight[it] = task }
            waiting += task
            workers.execute(task)
        }
        return waiting
    }

    private fun run(batch: List<String>) {
        try {
            val result = try {
                fetch(batch)
            } catch (_: RuntimeException) {
                CheckResult.Failed("check_failed")
            }
            when (result) {
                is CheckResult.Ok -> {
                    batch.forEachIndexed { i, sentence ->
                        val found = result.sentences.getOrNull(i).orEmpty()
                        remember(sentence, found.filter { it.end <= sentence.length && sentence.substring(it.start, it.end) == it.original }.map(::narrow))
                    }
                    pausedUntil = 0
                    lastFailure = null
                }
                is CheckResult.Failed -> {
                    pausedUntil = now() + if (result.error in networkFailures) retryNetworkAfter else retryAfter
                    lastFailure = result
                }
            }
        } finally {
            batch.forEach { inflight.remove(it) }
            listeners.forEach { it() }
        }
    }

    // Keeps a sentence's issues, and those of the sentence with each of them applied, so taking a suggestion asks the server nothing.
    private fun remember(sentence: String, issues: List<Issue>, depth: Int = 0) {
        checks.set(sentence, issues)
        if (depth >= DERIVED_DEPTH || issues.size > DERIVED_ISSUES) return
        for (issue in issues) {
            val applied = applyOne(sentence, issue, issues) ?: continue
            if (applied.text.isBlank() || checks.has(applied.text)) continue
            remember(applied.text, applied.rest, depth + 1)
        }
    }

    private fun batches(sentences: List<String>): List<List<String>> {
        val out = mutableListOf<MutableList<String>>()
        var chars = 0
        for (sentence in sentences) {
            val last = out.lastOrNull()
            if (last == null || last.size >= SENTENCES_PER_REQUEST || chars + sentence.length > CHARS_PER_REQUEST) {
                out += mutableListOf(sentence)
                chars = sentence.length
            } else {
                last += sentence
                chars += sentence.length
            }
        }
        return out
    }
}

data class Progress(val done: Int, val total: Int, val waiting: Boolean) {
    val complete: Boolean get() = done >= total
}

// Finds the issues of the text of one field, waiting only on finished sentences and checking the one being typed after a pause.
class Checker(private val shared: Shared, private val pause: Long = 1_000) {
    private var later: ScheduledFuture<*>? = null

    fun issues(text: String, wait: Long, everything: Boolean = false, caret: Int? = null): List<Issue> {
        schedule(null)
        val (skip, head) = if (everything) 0 to emptyList() else leadingFragment(text)
        val sentences = splitSentences(text.substring(skip)).map { it.copy(start = it.start + skip) }.filter { worthChecking(it.text) }
        val open = if (everything) null else sentences.lastOrNull()?.takeIf { !it.closed }
        val finished = sentences.filter { it != open }.sortedBy { distance(it, caret) }.map { it.text }
        await(finished.mapNotNull { withoutEnding(it)?.let(shared::pending) }, wait)
        finished.forEach(::reuseWithoutEnding)
        await(shared.request(finished), wait)
        schedule(open?.text)
        return head + sentences.flatMap { sentence ->
            val found = if (sentence == open) closestTo(sentence.text) else shared.checks.get(sentence.text).orEmpty()
            found.map { it.copy(start = it.start + sentence.start, end = it.end + sentence.start) }
        }
    }

    // The issues of the whole text already known, asking the server nothing, and how far the check of the text has come.
    fun cached(text: String): Pair<List<Issue>, Progress> {
        val sentences = splitSentences(text).filter { worthChecking(it.text) }
        sentences.forEach { reuseWithoutEnding(it.text) }
        val found = sentences.flatMap { sentence ->
            shared.checks.get(sentence.text).orEmpty().map { it.copy(start = it.start + sentence.start, end = it.end + sentence.start) }
        }
        val done = sentences.count { shared.checks.has(it.text) }
        return found to Progress(done, sentences.size, sentences.any { shared.pending(it.text) != null })
    }

    // Keeps what applying issues to a text leaves in each of its sentences, so the fixed text is known without asking the server.
    fun learn(text: String, applied: List<Issue>) {
        for (sentence in splitSentences(text)) {
            val known = shared.checks.get(sentence.text) ?: continue
            val end = sentence.start + sentence.text.length
            val local = applied.filter { it.start >= sentence.start && it.end <= end }.map { it.copy(start = it.start - sentence.start, end = it.end - sentence.start) }
            if (local.isEmpty()) continue
            var current = sentence.text
            var rest = known
            for (issue in local.sortedByDescending { it.start }) {
                val step = applyOne(current, issue, rest) ?: break
                current = step.text
                rest = step.rest
            }
            if (current != sentence.text) shared.checks.set(current, rest)
        }
    }

    private fun distance(sentence: Sentence, caret: Int?): Int {
        if (caret == null) return 0
        val end = sentence.start + sentence.text.length
        return if (caret < sentence.start) sentence.start - caret else maxOf(0, caret - end)
    }

    // A request whose window starts in the middle of a sentence: how much of it to skip and the issues of that piece, from the whole sentence.
    private fun leadingFragment(text: String): Pair<Int, List<Issue>> {
        val end = firstBreak.find(text) ?: return 0 to emptyList()
        val lead = text.length - text.trimStart().length
        val fragment = text.substring(lead, end.range.first + end.value.trimEnd().length)
        val issues = tailOf(fragment) ?: return 0 to emptyList()
        return end.range.last + 1 to issues.map { it.copy(start = it.start + lead, end = it.end + lead) }
    }

    // A finished sentence checked before its period was typed takes the issues found then, which all lie before the period.
    private fun reuseWithoutEnding(sentence: String) {
        if (shared.checks.has(sentence)) return
        val before = withoutEnding(sentence) ?: return
        shared.checks.get(before)?.let { shared.checks.set(sentence, it) }
    }

    private fun withoutEnding(sentence: String): String? = sentence.replace(ending, "").takeIf { it != sentence && it.isNotBlank() }

    // The issues known for the sentence being typed: its own, or those of the closest version checked, a word shorter or with its period.
    private fun closestTo(text: String): List<Issue> {
        shared.checks.get(text)?.let { return it }
        val keys = shared.checks.keys()
        keys.filter { it.length > text.length && it.startsWith(text) }.minByOrNull { it.length }?.let { longer ->
            return shared.checks.get(longer).orEmpty().filter { it.end <= text.length }
        }
        val shorter = keys.filter { it.length < text.length && text.startsWith(it) }.maxByOrNull { it.length } ?: return emptyList()
        return shared.checks.get(shorter).orEmpty()
    }

    // The issues of a cached sentence that ends with this text, for a request whose window starts in the middle of a sentence.
    private fun tailOf(text: String): List<Issue>? {
        if (shared.checks.has(text)) return null
        val whole = shared.checks.keys().firstOrNull { it.length > text.length && it.endsWith(text) } ?: return null
        val shift = whole.length - text.length
        return shared.checks.get(whole).orEmpty().filter { it.start >= shift }.map { it.copy(start = it.start - shift, end = it.end - shift) }
    }

    @Synchronized
    private fun schedule(open: String?) {
        later?.cancel(false)
        later = if (open == null || shared.checks.has(open)) null else shared.timer.schedule({ shared.request(listOf(open)) }, pause, TimeUnit.MILLISECONDS)
    }

    private fun await(futures: List<Future<*>>, wait: Long) {
        val deadline = System.currentTimeMillis() + wait
        for (future in futures) {
            val left = deadline - System.currentTimeMillis()
            if (left <= 0) return
            try {
                future.get(left, TimeUnit.MILLISECONDS)
            } catch (_: TimeoutException) {
                return
            } catch (_: ExecutionException) {
            }
        }
    }
}
