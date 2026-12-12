package keymap

import "testing"

func TestMacModifier(t *testing.T) {
	for _, tc := range []struct{ in, mac, windows uint32 }{
		{XK_Control_L, XK_Control_L, XK_Super_L},
		{XK_Control_R, XK_Control_R, XK_Super_R},
		{XK_Alt_L, XK_Super_L, XK_Meta_L},
		{XK_Alt_R, XK_Super_R, XK_Meta_R},
		{XK_Super_L, XK_Meta_L, XK_Control_L},
		{XK_Super_R, XK_Meta_R, XK_Control_R},
		{XK_Shift_L, XK_Shift_L, XK_Shift_L},
		{XK_Shift_R, XK_Shift_R, XK_Shift_R},
		{XK_ISO_Level3_Shift, XK_ISO_Level3_Shift, XK_ISO_Level3_Shift},
		{'c', 'c', 'c'},
		{0x01004e2d, 0x01004e2d, 0x01004e2d},
	} {
		for mode, want := range []uint32{tc.in, tc.mac, tc.windows, tc.in} {
			if got := MacModifier(mode, tc.in); got != want {
				t.Errorf("mode %d, keysym %#x: got %#x, want %#x", mode, tc.in, got, want)
			}
		}
	}
}
