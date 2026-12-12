// SPDX-License-Identifier: GPL-2.0-or-later

package keymap

// Saved configuration values and the order of the settings control.
const (
	MacOriginal = iota
	MacLayout
	WindowsLayout
)

// MacModifier maps a physical modifier after local shortcut processing.
// Apple Screen Sharing reads Super as Command and Meta as Option. Alt
// can also arrive as Command, so send Meta explicitly for Option.
// The same translation applies to presses and releases, including resets.
func MacModifier(mode int, sym uint32) uint32 {
	switch mode {
	case MacLayout:
		switch sym {
		case XK_Alt_L, XK_Alt_R:
			return XK_Super_L + (sym - XK_Alt_L)
		case XK_Super_L, XK_Super_R:
			return XK_Meta_L + (sym - XK_Super_L)
		}
	case WindowsLayout:
		switch sym {
		case XK_Control_L, XK_Control_R:
			return XK_Super_L + (sym - XK_Control_L)
		case XK_Super_L, XK_Super_R:
			return XK_Control_L + (sym - XK_Super_L)
		case XK_Alt_L, XK_Alt_R:
			return XK_Meta_L + (sym - XK_Alt_L)
		}
	}
	return sym
}
