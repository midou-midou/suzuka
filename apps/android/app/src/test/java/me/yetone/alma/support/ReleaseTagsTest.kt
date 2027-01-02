package me.yetone.alma.support

import org.junit.Assert.*
import org.junit.Test

class ReleaseTagsTest {
    @Test fun parsesReleaseTagsOnly() {
        assertEquals(listOf(0, 1, 0), ReleaseTags.version("v0.1.0"))
        assertEquals(listOf(2, 4, 1), ReleaseTags.version("v2.4.1"))
        assertNull(ReleaseTags.version("android-v2.4"))
        assertNull(ReleaseTags.version("ios-v1.69"))
        assertNull(ReleaseTags.version("v0.1.0-beta"))
        assertNull(ReleaseTags.version("v"))
        assertNull(ReleaseTags.version("v2..4"))
    }

    @Test fun comparesNumerically() {
        assertTrue(ReleaseTags.isNewer("0.2.0", "0.1.0"))
        assertTrue(ReleaseTags.isNewer("0.1.10", "0.1.9"))
        assertTrue(ReleaseTags.isNewer("0.1.1", "0.1.0"))
        assertTrue(ReleaseTags.isNewer("1.0.0", "0.9.9"))
        assertFalse(ReleaseTags.isNewer("0.1.0", "0.1.0"))
        assertFalse(ReleaseTags.isNewer("0.1.0", "0.1"))
        assertFalse(ReleaseTags.isNewer("0.0.9", "0.1.0"))
        assertFalse(ReleaseTags.isNewer("junk", "0.1.0"))
    }

    @Test fun picksNewestAboveCurrent() {
        val tags = listOf("v0.1.0", "v0.1.2", "v0.1.10", "v0.1.9", "android-v2.4", "v0.2.0-rc")
        assertEquals(listOf("v0.1.10", "v0.1.9"), ReleaseTags.newerTags(tags, "0.1.2"))
        assertEquals(emptyList<String>(), ReleaseTags.newerTags(tags, "0.1.10"))
    }

    @Test fun readsMatchingRefs() {
        val refs = JsonValue.parse("""[{"ref":"refs/tags/v0.1.0"},{"ref":"refs/tags/v0.1.1"}]""")!!
        assertEquals(listOf("v0.1.0", "v0.1.1"), ReleaseTags.tagsFromRefs(refs))
    }

    @Test fun releasePrefersTheApk() {
        val json = JsonValue.parse(
            """{"tag_name":"v0.1.1","draft":false,"html_url":"https://github.com/midou-midou/suzuka/releases/tag/v0.1.1",
               "assets":[{"name":"notes.txt","browser_download_url":"https://x/notes.txt"},
                         {"name":"suzuka-0.1.1-android-arm64.apk","browser_download_url":"https://github.com/midou-midou/suzuka/releases/download/v0.1.1/suzuka-0.1.1-android-arm64.apk"}]}""",
        )!!
        assertEquals(
            AppUpdate.Release("0.1.1", "https://github.com/midou-midou/suzuka/releases/download/v0.1.1/suzuka-0.1.1-android-arm64.apk"),
            ReleaseTags.release(json),
        )
    }

    @Test fun releaseFallsBackToThePage() {
        val json = JsonValue.parse("""{"tag_name":"v0.1.1","html_url":"https://example/page","assets":[]}""")!!
        assertEquals(AppUpdate.Release("0.1.1", "https://example/page"), ReleaseTags.release(json))
    }

    @Test fun skipsDrafts() {
        val json = JsonValue.parse("""{"tag_name":"v0.1.1","draft":true,"html_url":"https://example/page"}""")!!
        assertNull(ReleaseTags.release(json))
    }

    @Test fun readsTheReleasesPageDownloadLinks() {
        val page = """
            <a href="https://github.com/midou-midou/suzuka/releases/download/v0.1.1/suzuka-0.1.1-android-arm64.apk">
            <a href="https://github.com/midou-midou/suzuka/releases/download/v0.1.10/suzuka-0.1.10-android-arm64.apk">
            <a href="https://github.com/midou-midou/suzuka/releases/download/v0.1.10/suzuka-0.1.10-mac-arm64.dmg">
        """
        val r = ReleaseTags.releaseFromPage(page, "0.1.0")!!
        assertEquals("0.1.10", r.version)
        assertEquals("https://github.com/midou-midou/suzuka/releases/download/v0.1.10/suzuka-0.1.10-android-arm64.apk", r.url)
        assertTrue(r.isApk)
        assertNull(r.digest)
        assertNull(ReleaseTags.releaseFromPage(page, "0.1.10"))
        assertNull(ReleaseTags.releaseFromPage("<html></html>", "0.1.0"))
    }

    // PM-391: the compile profile sits next to the release APK.
    @Test fun profileIsTheApkWithDm() {
        assertEquals(
            "https://github.com/midou-midou/suzuka/releases/download/v0.1.1/suzuka-0.1.1-android-arm64.dm",
            ReleaseTags.profileUrl("https://github.com/midou-midou/suzuka/releases/download/v0.1.1/suzuka-0.1.1-android-arm64.apk"),
        )
        assertNull(ReleaseTags.profileUrl("https://github.com/midou-midou/suzuka/releases/tag/v0.1.1"))
        assertNull(ReleaseTags.profileUrl("https://example.com/suzuka-0.1.1-android-arm64.apk"))
    }

    @Test fun onlyAZipCountsAsAProfile() {
        val zip = byteArrayOf(0x50, 0x4B, 3, 4)
        assertTrue(ReleaseTags.looksLikeProfile(zip, 8_000))
        assertFalse(ReleaseTags.looksLikeProfile("<htm".toByteArray(), 8_000))
        assertFalse(ReleaseTags.looksLikeProfile(zip, 10))
        assertFalse(ReleaseTags.looksLikeProfile(zip, ReleaseTags.PROFILE_MAX + 1))
    }
}
