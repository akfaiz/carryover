package kit

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"unicode"
	"unicode/utf16"
)

// FormatBytes writes a size as "1.5 MB".
func FormatBytes(n int64) string {
	if n <= 0 {
		return "0 B"
	}
	units := []string{"B", "KB", "MB", "GB"}
	f := float64(n)
	i := 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%.0f %s", f, units[i])
	}
	return fmt.Sprintf("%.1f %s", f, units[i])
}

// initials are the letters of a cover's placeholder: the first of the name's
// first two words, or two of its only word. The Android app makes the same.
func initials(name string) string {
	var words [][]rune
	for _, w := range strings.FieldsFunc(name, func(r rune) bool { return strings.ContainsRune(" -:_", r) }) {
		if rs := []rune(w); unicode.IsLetter(rs[0]) || unicode.IsDigit(rs[0]) {
			words = append(words, rs)
		}
	}
	switch len(words) {
	case 0:
		return "?"
	case 1:
		return strings.ToUpper(string(words[0][:min(2, len(words[0]))]))
	}
	return strings.ToUpper(string(words[0][:1]) + string(words[1][:1]))
}

// nameHue is the hue (0 to 360) of a cover's placeholder: the same for a name
// on every device, Android's included (its String.hashCode).
func nameHue(name string) float64 {
	var h int32
	for _, u := range utf16.Encode([]rune(name)) {
		h = 31*h + int32(u)
	}
	return float64((h%360 + 360) % 360)
}

// hsv is the color of a hue (0 to 360) with a saturation and a value (0 to 1).
func hsv(hue, s, v float64) color.NRGBA {
	ch := func(n float64) uint8 {
		k := math.Mod(n+hue/60, 6)
		return uint8(math.Round(255 * (v - v*s*max(0, min(k, 4-k, 1)))))
	}
	return color.NRGBA{ch(5), ch(3), ch(1), 0xff}
}

func pct(bytes, total int64) float64 {
	if total <= 0 {
		return 0
	}
	return math.Min(1, float64(bytes)/float64(total))
}
