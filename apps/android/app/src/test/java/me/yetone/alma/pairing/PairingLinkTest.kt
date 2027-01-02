package me.yetone.alma.pairing

import java.net.URI
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class PairingLinkTest {
    @Test fun encryptedDesktopLinkWorksWithBothSchemes() {
        val query = "u=https%3A%2F%2Frelay.example%3A8443%2Fproxy&k=test%2Bcode%3D&e2e=1"
        val expected = PairingLink(URI("https://relay.example:8443/proxy"), true, "test+code=")
        for (scheme in listOf("suzuka", "alma")) {
            assertEquals(expected, PairingLink.parse(" $scheme://connect?$query\n"))
        }
    }

    @Test fun plainDesktopLinkPreservesConnectPath() {
        assertEquals(
            PairingLink(URI("https://relay.example/c/demo"), false, ""),
            PairingLink.parse("suzuka://connect?u=https%3A%2F%2Frelay.example%2Fc%2Fdemo")
        )
    }

    @Test fun rejectsUnrelatedLinks() {
        assertNull(PairingLink.parse("other://connect?u=https://relay.example"))
        assertNull(PairingLink.parse("suzuka://thread?u=https://relay.example"))
        assertNull(PairingLink.parse("suzuka://connect?u=file:///demo"))
    }
}
