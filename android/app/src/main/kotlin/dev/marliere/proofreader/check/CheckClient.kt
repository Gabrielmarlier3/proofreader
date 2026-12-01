package dev.marliere.proofreader.check

import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URL
import java.net.UnknownHostException

data class Answers(val memory: Int, val model: Int)

sealed interface CheckResult {
    data class Ok(val sentences: List<List<Issue>>) : CheckResult

    data class Failed(val error: String, val resetsAt: String? = null) : CheckResult
}

// Turns the answer of the server into issues or the name of the failure, as the extension does.
fun interpret(status: Int, body: String): CheckResult {
    val data = try {
        JSONObject(body.ifBlank { "{}" })
    } catch (_: JSONException) {
        JSONObject()
    }
    val paragraphs = data.optJSONArray("paragraphs")
    if (status == 200 && paragraphs != null) {
        return CheckResult.Ok((0 until paragraphs.length()).map { i -> issuesOf(paragraphs.optJSONObject(i)?.optJSONArray("issues")) })
    }
    val error = data.optString("error")
    return when {
        status == 401 -> CheckResult.Failed("unauthorized")
        status == 429 && error == "subscription_limit" -> CheckResult.Failed("subscription_limit", data.optString("resets_at").ifBlank { null })
        status == 429 -> CheckResult.Failed("rate_limited")
        status == 503 && error == "billing_guard" -> CheckResult.Failed("billing_guard")
        else -> CheckResult.Failed("check_failed")
    }
}

private fun issuesOf(array: JSONArray?): List<Issue> {
    if (array == null) return emptyList()
    return (0 until array.length()).mapNotNull { i ->
        val item = array.optJSONObject(i) ?: return@mapNotNull null
        Issue(
            start = item.optInt("start", -1),
            end = item.optInt("end", -1),
            original = item.optString("original"),
            suggestion = item.optString("suggestion"),
            kind = Kind.of(item.optString("kind")),
            reason = item.optString("reason"),
        ).takeIf { it.start in 0..it.end }
    }
}

// Names a failure to reach the server: a name the phone could not resolve, or a server it could not talk to.
fun networkFailure(failure: IOException): String = if (failure is UnknownHostException) "dns" else "offline"

// Sends sentences to a server of the person's own, telling an unreachable server apart from one that refused.
class CheckClient(
    private val serverUrl: String,
    private val accessKey: String,
    private val connectTimeout: Int = 4_000,
    private val readTimeout: Int = 40_000,
) {
    // Tells the server to forget a sentence whose fix the person turned down; false when the server could not be told.
    fun forget(sentence: String, locale: String, original: String): Boolean {
        val body = JSONObject().put("paragraph", sentence).put("locale", locale).put("original", original).toString()
        return send("POST", "/v1/forget", body)?.first == 204
    }

    // How many sentences of the last week the server answered from memory and by claude, or null when it does not say.
    fun answers(): Answers? {
        val (status, body) = send("GET", "/v1/stats", null) ?: return null
        if (status != 200) return null
        return try {
            val data = JSONObject(body)
            Answers(data.getInt("memory"), data.getInt("model"))
        } catch (_: JSONException) {
            null
        }
    }

    private fun send(method: String, path: String, body: String?): Pair<Int, String>? {
        val connection = try {
            URL(URL(serverUrl), path).openConnection() as HttpURLConnection
        } catch (_: IOException) {
            return null
        }
        return try {
            connection.requestMethod = method
            connection.connectTimeout = connectTimeout
            connection.readTimeout = connectTimeout
            connection.useCaches = false
            connection.setRequestProperty("Authorization", "Bearer $accessKey")
            if (body != null) {
                connection.doOutput = true
                connection.setRequestProperty("Content-Type", "application/json")
                connection.outputStream.use { it.write(body.toByteArray(Charsets.UTF_8)) }
            }
            val status = connection.responseCode
            val stream = if (status in 200..299) connection.inputStream else connection.errorStream
            status to (stream?.bufferedReader(Charsets.UTF_8)?.use { it.readText() } ?: "")
        } catch (_: IOException) {
            null
        } finally {
            connection.disconnect()
        }
    }

    fun check(sentences: List<String>, locale: String): CheckResult {
        val connection = try {
            URL(URL(serverUrl), "/v1/check").openConnection() as HttpURLConnection
        } catch (_: IOException) {
            return CheckResult.Failed("offline")
        }
        return try {
            connection.requestMethod = "POST"
            connection.connectTimeout = connectTimeout
            connection.readTimeout = readTimeout
            connection.doOutput = true
            connection.useCaches = false
            connection.setRequestProperty("Content-Type", "application/json")
            connection.setRequestProperty("Authorization", "Bearer $accessKey")
            val body = JSONObject().put("paragraphs", JSONArray(sentences)).put("locale", locale).toString()
            connection.outputStream.use { it.write(body.toByteArray(Charsets.UTF_8)) }
            val status = connection.responseCode
            val stream = if (status in 200..299) connection.inputStream else connection.errorStream
            interpret(status, stream?.bufferedReader(Charsets.UTF_8)?.use { it.readText() } ?: "")
        } catch (failure: IOException) {
            CheckResult.Failed(networkFailure(failure))
        } finally {
            connection.disconnect()
        }
    }
}
