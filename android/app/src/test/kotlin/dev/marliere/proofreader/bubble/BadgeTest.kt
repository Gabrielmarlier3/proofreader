package dev.marliere.proofreader.bubble

import dev.marliere.proofreader.check.CheckResult
import dev.marliere.proofreader.check.Progress
import org.junit.Assert.assertEquals
import org.junit.Test

class BadgeTest {
    private val done = Progress(done = 2, total = 2, waiting = false)
    private val waiting = Progress(done = 1, total = 2, waiting = true)
    private val unchecked = Progress(done = 1, total = 2, waiting = false)

    @Test
    fun showsACheckWhenACheckOfTheWholeTextFindsNothing() {
        assertEquals(Badge.Checking, nextBadge(Badge.Hidden, 0, waiting, asked = true, failure = null))
        assertEquals(Badge.Clean, nextBadge(Badge.Checking, 0, done, asked = true, failure = null))
        assertEquals(Badge.Clean, nextBadge(Badge.Clean, 0, done, asked = true, failure = null))
    }

    @Test
    fun showsACheckWhenTheLastErrorIsFixed() {
        assertEquals(Badge.Clean, nextBadge(Badge.Count(1), 0, done, asked = true, failure = null))
    }

    @Test
    fun showsNoCheckWhileTypingOrWhenNothingWasChecked() {
        assertEquals(Badge.Hidden, nextBadge(Badge.Hidden, 0, done, asked = true, failure = null))
        assertEquals(Badge.Hidden, nextBadge(Badge.Clean, 0, unchecked, asked = false, failure = null))
        assertEquals(Badge.Hidden, nextBadge(Badge.Count(2), 0, done, asked = false, failure = null))
    }

    @Test
    fun showsAFailureInsteadOfACheck() {
        assertEquals(Badge.Failed("offline", null), nextBadge(Badge.Checking, 0, unchecked, asked = true, failure = CheckResult.Failed("offline")))
    }

    @Test
    fun keepsTheCountWithTheWaveWhileTheRestIsChecked() {
        assertEquals(Badge.Count(2, pending = true), nextBadge(Badge.Checking, 2, waiting, asked = true, failure = null))
        assertEquals(Badge.Count(2), nextBadge(Badge.Count(2, pending = true), 2, done, asked = true, failure = null))
    }
}
