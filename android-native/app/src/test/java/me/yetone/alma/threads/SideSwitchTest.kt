package me.yetone.alma.threads

import org.junit.Assert.assertEquals
import org.junit.Test

class SideSwitchTest {
    @Test fun herdrToggleControlsSecondTab() {
        assertEquals(listOf(SidebarSide.Alma, SidebarSide.Herdr), switchSides(SidebarSide.Alma, herdr = true, alma = true))
        assertEquals(listOf(SidebarSide.Alma), switchSides(SidebarSide.Alma, herdr = false, alma = true))
    }

    /** The side on screen keeps its tab when its setting goes off. */
    @Test fun theSideShownIsAlwaysThere() {
        assertEquals(listOf(SidebarSide.Alma, SidebarSide.Herdr), switchSides(SidebarSide.Alma, herdr = true, alma = false))
        assertEquals(listOf(SidebarSide.Alma, SidebarSide.Herdr), switchSides(SidebarSide.Herdr, herdr = false, alma = true))
    }
}
