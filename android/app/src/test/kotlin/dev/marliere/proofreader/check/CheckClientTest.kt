package dev.marliere.proofreader.check

import org.json.JSONObject
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test
import java.net.ServerSocket
import java.util.Collections
import kotlin.concurrent.thread

class CheckClientTest {
    private lateinit var server: ServerSocket
    private val seen: MutableList<Pair<String?, JSONObject>> = Collections.synchronizedList(mutableListOf())
    private val paths: MutableList<String> = Collections.synchronizedList(mutableListOf())

    @Before
    fun start() {
        server = ServerSocket(0)
        thread(isDaemon = true) {
            while (!server.isClosed) {
                val socket = try { server.accept() } catch (_: Exception) { break }
                socket.use {
                    val input = it.getInputStream().bufferedReader(Charsets.UTF_8)
                    val headers = generateSequence { input.readLine() }.takeWhile { line -> line.isNotEmpty() }.toList()
                    val path = headers.first().split(' ')[1]
                    paths += path
                    val length = headers.firstOrNull { line -> line.startsWith("Content-Length:", ignoreCase = true) }?.substringAfter(':')?.trim()?.toInt() ?: 0
                    val body = CharArray(length).also { chars -> var read = 0; while (read < length) read += input.read(chars, read, length - read) }
                    val authorization = headers.firstOrNull { line -> line.startsWith("Authorization:", ignoreCase = true) }?.substringAfter(':')?.trim()
                    seen += authorization to JSONObject(String(body).ifBlank { "{}" })
                    val (status, answer) = if (authorization != "Bearer right") {
                        "401 Unauthorized" to """{"error":"unauthorized"}"""
                    } else if (path == "/v1/forget") {
                        "204 No Content" to ""
                    } else if (path == "/v1/stats") {
                        "200 OK" to """{"days":7,"memory":3,"model":1}"""
                    } else {
                        "200 OK" to """{"paragraphs":[{"issues":[{"start":16,"end":22,"original":"amanha","suggestion":"amanhã","kind":"spelling","reason":"Leva til."}]},{"issues":[]}]}"""
                    }
                    val bytes = answer.toByteArray(Charsets.UTF_8)
                    val out = it.getOutputStream()
                    out.write("HTTP/1.1 $status\r\nContent-Type: application/json\r\nContent-Length: ${bytes.size}\r\nConnection: close\r\n\r\n".toByteArray())
                    out.write(bytes)
                    out.flush()
                }
            }
        }
    }

    @After
    fun stop() = server.close()

    private val address get() = "http://127.0.0.1:${server.localPort}"

    @Test
    fun sendsTheSentencesWithTheKeyAndReadsTheIssues() {
        val result = CheckClient(address, "right").check(listOf("Eu vou na praia amanha.", "Tudo certo aqui."), "pt-BR")
        assertEquals(CheckResult.Ok(listOf(listOf(Issue(16, 22, "amanha", "amanhã", Kind.SPELLING, "Leva til.")), emptyList())), result)
        assertEquals("Bearer right", seen.single().first)
        assertEquals("pt-BR", seen.single().second.getString("locale"))
        assertEquals(2, seen.single().second.getJSONArray("paragraphs").length())
    }

    @Test
    fun tellsTheServerToForgetASentenceAndReadsWhatItAnsweredFromMemory() {
        val client = CheckClient(address, "right")
        assertEquals(true, client.forget("Eu vou amanha.", "pt-BR", "amanha"))
        assertEquals("/v1/forget", paths.last())
        assertEquals("Eu vou amanha.", seen.last().second.getString("paragraph"))
        assertEquals("amanha", seen.last().second.getString("original"))
        assertEquals(Answers(memory = 3, model = 1), client.answers())
        assertEquals(null, CheckClient(address, "wrong").answers())
        assertEquals(false, CheckClient("http://127.0.0.1:1", "right").forget("x", "pt-BR", "x"))
    }

    @Test
    fun tellsARefusedKeyFromAServerThatCannotBeReached() {
        assertEquals(CheckResult.Failed("unauthorized"), CheckClient(address, "wrong").check(listOf("Oi tudo bem?"), "pt-BR"))
        val closed = ServerSocket(0).use { it.localPort }
        assertEquals(CheckResult.Failed("offline"), CheckClient("http://127.0.0.1:$closed", "right", connectTimeout = 500).check(listOf("Oi tudo bem?"), "pt-BR"))
    }

    @Test
    fun tellsAServerNameThatDoesNotResolveFromOneThatDoesNotAnswer() {
        assertEquals("dns", networkFailure(java.net.UnknownHostException("prod.example")))
        assertEquals("offline", networkFailure(java.net.ConnectException("refused")))
        assertEquals("offline", networkFailure(java.net.SocketTimeoutException("slow")))
        assertEquals(CheckResult.Failed("dns"), CheckClient("https://name-that-does-not-exist.invalid", "right", connectTimeout = 500).check(listOf("Oi tudo bem?"), "pt-BR"))
    }

    @Test
    fun readsTheLimitOfTheSubscriptionWithItsReset() {
        assertEquals(CheckResult.Failed("subscription_limit", "2026-11-30T18:00:00Z"), interpret(429, """{"error":"subscription_limit","resets_at":"2026-11-30T18:00:00Z"}"""))
        assertEquals(CheckResult.Failed("billing_guard"), interpret(503, """{"error":"billing_guard"}"""))
        assertEquals(CheckResult.Failed("check_failed"), interpret(502, "not json"))
    }
}
