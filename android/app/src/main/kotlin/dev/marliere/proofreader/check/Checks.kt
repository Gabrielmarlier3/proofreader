package dev.marliere.proofreader.check

// The issues of each checked sentence, the oldest dropped first, kept in memory only.
class Checks(private val limit: Int = 2000) {
    private val entries = object : LinkedHashMap<String, List<Issue>>(256, 0.75f, true) {
        override fun removeEldestEntry(eldest: MutableMap.MutableEntry<String, List<Issue>>): Boolean = size > limit
    }

    @Synchronized
    fun get(sentence: String): List<Issue>? = entries[sentence]

    @Synchronized
    fun has(sentence: String): Boolean = entries.containsKey(sentence)

    @Synchronized
    fun keys(): List<String> = entries.keys.toList()

    @Synchronized
    fun remove(sentence: String) {
        entries.remove(sentence)
    }

    @Synchronized
    fun set(sentence: String, issues: List<Issue>) {
        entries[sentence] = issues
    }
}
