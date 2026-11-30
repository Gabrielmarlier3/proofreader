package dev.marliere.proofreader.check

import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.ExecutionException
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors
import java.util.concurrent.Future
import java.util.concurrent.FutureTask
import java.util.concurrent.ScheduledExecutorService
import java.util.concurrent.ScheduledFuture
import java.util.concurrent.TimeUnit
import java.util.concurrent.TimeoutException

private const val SENTENCES_PER_REQUEST = 8
private const val CHARS_PER_REQUEST = 1500

// What every checker of the app shares: the cache, the threads that talk to the server and the pause after a failure.
class Shared(
    private val fetch: (List<String>) -> CheckResult,
    val checks: Checks = Checks(),
    private val workers: ExecutorService = Executors.newFixedThreadPool(2),
    val timer: ScheduledExecutorService = Executors.newSingleThreadScheduledExecutor(),
    private val retryAfter: Long = 30_000,
    private val now: () -> Long = System::currentTimeMillis,
) {
    private val inflight = ConcurrentHashMap<String, Future<*>>()

    @Volatile
    private var failedAt = 0L

    @Volatile
    var lastFailure: CheckResult.Failed? = null
        private set

    // Starts checking the sentences neither known nor on their way, unless the server failed a moment ago, and returns what to wait for.
    fun request(sentences: List<String>): List<Future<*>> {
        val waiting = sentences.mapNotNull { inflight[it] }.toMutableList()
        val missing = sentences.distinct().filter { !checks.has(it) && !inflight.containsKey(it) }
        if (missing.isEmpty() || (failedAt > 0 && now() - failedAt < retryAfter)) return waiting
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
            when (val result = fetch(batch)) {
                is CheckResult.Ok -> {
                    batch.forEachIndexed { i, sentence ->
                        val found = result.sentences.getOrNull(i).orEmpty()
                        checks.set(sentence, found.filter { it.end <= sentence.length && sentence.substring(it.start, it.end) == it.original }.map(::narrow))
                    }
                    failedAt = 0
                    lastFailure = null
                }
                is CheckResult.Failed -> {
                    failedAt = now()
                    lastFailure = result
                }
            }
        } finally {
            batch.forEach { inflight.remove(it) }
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

// Finds the issues of the text of one field, waiting only on finished sentences and checking the one being typed after a pause.
class Checker(private val shared: Shared, private val pause: Long = 1_000) {
    private var later: ScheduledFuture<*>? = null

    fun issues(text: String, wait: Long, everything: Boolean = false): List<Issue> {
        val sentences = splitSentences(text).filter { worthChecking(it.text) }
        val open = if (everything) null else sentences.lastOrNull()?.takeIf { !it.closed }
        val first = sentences.firstOrNull()
        val cut = if (everything || first == null || first == open) null else tailOf(first.text)
        val now = sentences.filter { it != open && !(it == first && cut != null) }.map { it.text }
        await(shared.request(now), wait)
        schedule(open?.text)
        return sentences.flatMap { sentence ->
            val found = if (sentence == first && cut != null) cut else shared.checks.get(sentence.text).orEmpty()
            found.map { it.copy(start = it.start + sentence.start, end = it.end + sentence.start) }
        }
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
