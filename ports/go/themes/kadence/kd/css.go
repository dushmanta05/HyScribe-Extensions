// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import (
	"math"
	"strings"
)

// CSS is Kadence\Kadence_CSS, the builder of minified CSS: rules go to the
// current selector, a selector's rules to the output or the current media
// query when the selector changes.
type CSS struct {
	selector, css, output, mediaOutput string
	media                              V
}

// special are the properties add_property() hands to add_special_rules().
var special = []string{"border-top-left-radius", "border-top-right-radius", "border-bottom-left-radius",
	"border-bottom-right-radius", "transition", "transition-delay", "transition-duration", "transition-property",
	"transition-timing-function", "background-image", "content", "line-height"}

// sel is set_selector().
func (c *CSS) sel(selector string) {
	if c.selector != "" {
		c.flush()
	}
	c.selector = selector
}

func (c *CSS) rule(property string, value V, prefix string) {
	if Truthy(value) {
		c.css += prefix + property + ":" + value.String() + ";"
	}
}

// prop is add_property().
func (c *CSS) prop(property string, value V) {
	if !inStrings(property, special) {
		c.rule(property, value, "")
		return
	}
	switch property {
	case "border-top-left-radius", "border-top-right-radius", "border-bottom-left-radius", "border-bottom-right-radius":
		c.rule(property, value, "")
		c.rule(property, value, "-webkit-")
		corner := strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(property, "border-"), "-radius"), "-", "")
		c.rule("border-radius-"+corner, value, "-moz-")
	case "background-image":
		if s := value.String(); strings.HasPrefix(s, "var(") {
			c.rule(property, value, "")
		} else {
			c.rule(property, S("url('"+s+"')"), "")
		}
	case "content":
		c.rule(property, S(`"`+value.String()+`"`), "")
	case "line-height":
		if value.IsNumeric() && Loose(I(0), value) {
			value = S("0px")
		}
		c.rule(property, value, "")
	default:
		c.rule(property, value, "")
		c.rule(property, value, "-webkit-")
		c.rule(property, value, "-moz-")
	}
}

// p is add_property() of a literal value.
func (c *CSS) p(property, value string) { c.prop(property, S(value)) }

// startMedia is start_media_query(); a null or empty query stops it.
func (c *CSS) startMedia(query V) {
	c.flush()
	if Truthy(c.media) && c.mediaOutput != "" {
		c.output += "@media all and " + c.media.String() + "{" + c.mediaOutput + "}"
		c.mediaOutput = ""
	}
	c.media = query
}

func (c *CSS) stop() { c.startMedia(none) }

// flush is add_selector_rules_to_output().
func (c *CSS) flush() {
	if c.css == "" {
		return
	}
	out := c.selector + "{" + c.css + "}"
	if Truthy(c.media) {
		c.mediaOutput += out
	} else {
		c.output += out
	}
	c.css = ""
}

// out is css_output(): an open media query's rules are left out, as PHP leaves them.
func (c *CSS) out() string {
	c.flush()
	return c.output
}

func inStrings(s string, list []string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// nonEmpty is `isset( $a[ $k ] ) && ! empty( $a[ $k ] ) ? $a[ $k ] : $def`.
func nonEmpty(a V, k string, def V) V {
	if v := a.Get(k); Truthy(v) {
		return v
	}
	return def
}

// num is a value in PHP's arithmetic, as a float: integral results print as PHP's ints do.
func num(v V) float64 { return v.Num().Float() }

// renderFontFamily is Kadence_CSS::render_font_family().
func renderFontFamily(font V, area string) V {
	if !font.IsArray() || Empty(font) || Empty(font.Get("family")) {
		return B(false)
	}
	family := font.Get("family").String()
	google := Same(font.Get("google"), B(true))
	if google {
		addGoogleFont(font, area)
	}
	if !strings.ContainsAny(family, `",`) && strings.ContainsAny(family, " .") {
		family = "'" + family + "'"
	}
	if google && family != "inherit" {
		if fb := font.Get("fallback"); Truthy(fb) {
			if fb.Is("display") || fb.Is("handwriting") {
				family += ", cursive"
			} else {
				family += ", " + fb.String()
			}
		} else {
			family += ", var(--global-fallback-font)"
		}
	}
	return applyFilters("kadence_theme_font_family_string", S(family))
}

// font is Kadence_CSS::render_font( $font, $css, $inherit ).
func (c *CSS) font(font V, inherit string) {
	if !font.IsArray() || Empty(font) {
		return
	}
	if v := font.Get("style"); Truthy(v) {
		c.prop("font-style", v)
	}
	if v := font.Get("weight"); Truthy(v) {
		c.prop("font-weight", v)
	}
	if clamped := clampValue(font); clamped != "" {
		c.p("font-size", clamped)
	} else if size := font.At("size", "desktop"); Truthy(size) {
		c.p("font-size", size.String()+nonEmpty(font, "sizeType", S("px")).String())
	}
	lineType := nonEmpty(font, "lineType", S("")).String()
	if lineType == "-" {
		lineType = ""
	}
	if lh := font.At("lineHeight", "desktop"); lh.IsNumeric() {
		c.p("line-height", lh.String()+lineType)
	}
	if ls := font.At("letterSpacing", "desktop"); ls.IsNumeric() {
		c.p("letter-spacing", ls.String()+nonEmpty(font, "spacingType", S("em")).String())
	}
	google := Same(font.Get("google"), B(true))
	if font.Get("family").Is("inherit") {
		addGoogleVariant(font)
	}
	family := ""
	if f := font.Get("family"); Truthy(f) && !f.Is("inherit") {
		family = f.String()
	}
	if family != "" {
		switch {
		case inherit == "body":
			family = "var(--global-body-font-family)"
		case inherit == "primary_nav":
			family = "var(--global-primary-nav-font-family)"
		case !strings.ContainsAny(family, `",`) && strings.Contains(family, " "):
			family = "'" + family + "'"
		}
		if google && !strings.HasPrefix(family, "var(") {
			fb := font.Get("fallback")
			switch {
			case !Truthy(fb):
				family += ", var(--global-fallback-font)"
			case fb.Is("handwriting"):
				family += ", cursive"
			case fb.Is("display"):
				family += ", var(--global-display-fallback-font)"
			default:
				family += ", " + fb.String()
			}
		}
		c.prop("font-family", applyFilters("kadence_theme_font_family_string", S(family)))
		if google {
			if inherit == "body" {
				addGoogleFont(font, inherit)
			} else {
				addGoogleFont(font, "")
			}
		}
	}
	if v := font.Get("transform"); Truthy(v) {
		c.prop("text-transform", v)
	}
	if v := font.Get("color"); Truthy(v) {
		c.prop("color", renderColor(v))
	}
}

// renderColor is render_color(): a palette name becomes its variable.
func renderColor(color V) V {
	if Empty(color) {
		return B(false)
	}
	if !color.IsArray() && strings.Contains(color.String(), "palette") {
		return S("var(--global-" + color.String() + ")")
	}
	return color
}

// renderColorOrGradient is render_color_or_gradient().
func renderColorOrGradient(color V) V {
	if Empty(color) {
		return B(false)
	}
	if !color.IsArray() && strings.HasPrefix(color.String(), "palette") {
		return S("var(--global-" + color.String() + ")")
	}
	return color
}

// hex2rgb is Kadence_CSS::hex2rgb().
func hex2rgb(hex V) string {
	if Empty(hex) {
		return ""
	}
	if hex.Is("transparent") {
		return "255, 255, 255"
	}
	h := strings.ReplaceAll(hex.String(), "#", "")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	} else if len(h) != 6 {
		return "255, 255, 255"
	}
	return hexdec(h[0:2]) + ", " + hexdec(h[2:4]) + ", " + hexdec(h[4:6])
}

// hexdec is hexdec(): characters that are not hex digits are skipped.
func hexdec(s string) string {
	n := int64(0)
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= '0' && c <= '9':
			n = n*16 + int64(c-'0')
		case c >= 'a' && c <= 'f':
			n = n*16 + int64(c-'a'+10)
		case c >= 'A' && c <= 'F':
			n = n*16 + int64(c-'A'+10)
		}
	}
	return I(n).String()
}

// renderRange is render_range( $size, $device ), of Kadence_CSS and of the
// styles component alike: a responsive number with its unit.
func renderRange(size V, device string) V {
	v := size.At("size", device)
	if !size.IsArray() || Empty(size) || !size.Get("size").IsArray() || !v.IsNumeric() {
		return B(false)
	}
	unit := S("px")
	if u := size.Get("unit"); u.IsArray() {
		unit = nonEmpty(u, device, unit)
	}
	return S(v.String() + unit.String())
}

// renderShadow is render_shadow().
func renderShadow(shadow V) V {
	if !shadow.IsArray() || Empty(shadow) {
		return B(false)
	}
	for _, k := range []string{"color", "hOffset", "vOffset", "blur", "spread", "inset"} {
		if !shadow.Isset(k) {
			return B(false)
		}
	}
	if Same(shadow.Get("disabled"), B(true)) {
		return B(false)
	}
	out := ""
	if Truthy(shadow.Get("inset")) {
		out = "inset "
	}
	for _, k := range []string{"hOffset", "vOffset", "blur", "spread"} {
		out += nonEmpty(shadow, k, S("0")).String() + "px "
	}
	if color := shadow.Get("color"); Truthy(color) {
		return S(out + renderColor(color).String())
	}
	return S(out + "rgba(0,0,0,0.0)")
}

// measureOf is the four sides of a measure with its unit.
func measureOf(size V, unit string) V {
	parts := make([]string, 4)
	for i, k := range []string{"0", "1", "2", "3"} {
		if v := size.Get(k); v.IsNumeric() {
			parts[i] = v.String() + unit
		} else {
			parts[i] = "0" + unit
		}
	}
	return S(strings.Join(parts, " "))
}

// renderMeasure is Kadence_CSS::render_measure().
func renderMeasure(measure V) V {
	size := measure.Get("size")
	if !measure.IsArray() || Empty(measure) || !size.IsArray() || !size.Isset("0") {
		return B(false)
	}
	if !size.Get("0").IsNumeric() && !size.Get("1").IsNumeric() && !size.Get("2").IsNumeric() && !size.Get("3").IsNumeric() {
		return B(false)
	}
	return measureOf(size, nonEmpty(measure, "unit", S("px")).String())
}

// measure is the styles component's render_measure(), which only asks whether the first side is a number.
func measure(m V) V {
	size := m.Get("size")
	if !m.IsArray() || Empty(m) || !size.IsArray() || !size.Get("0").IsNumeric() {
		return B(false)
	}
	return measureOf(size, nonEmpty(m, "unit", S("px")).String())
}

// responsiveMeasure is the styles component's render_responsive_measure().
func responsiveMeasure(m V, device string, allowPart bool) V {
	size := m.At("size", device)
	if !m.IsArray() || Empty(m) || !m.Get("size").IsArray() || !size.IsArray() {
		return B(false)
	}
	if !allowPart && !size.Get("0").IsNumeric() && !size.Get("1").IsNumeric() && !size.Get("2").IsNumeric() && !size.Get("3").IsNumeric() {
		return B(false)
	}
	return measureOf(size, nonEmpty(m.Get("unit"), device, S("px")).String())
}

// renderFontSize is render_font_size().
func renderFontSize(font V, device string) V {
	v := font.At("size", device)
	if !font.IsArray() || !font.Get("size").IsArray() || !Truthy(v) {
		return B(false)
	}
	return S(v.String() + nonEmpty(font, "sizeType", S("px")).String())
}

// fontHeight is the styles component's render_font_height(): no unit by default.
func fontHeight(font V, device string) V {
	v := font.At("lineHeight", device)
	if !font.IsArray() || !font.Get("lineHeight").IsArray() || !Truthy(v) {
		return B(false)
	}
	unit := nonEmpty(font, "lineType", S("")).String()
	if unit == "-" {
		unit = ""
	}
	return S(v.String() + unit)
}

// renderFontSpacing is render_font_spacing().
func renderFontSpacing(font V, device string) V {
	v := font.At("letterSpacing", device)
	if !font.IsArray() || !font.Get("letterSpacing").IsArray() || !Truthy(v) {
		return B(false)
	}
	return S(v.String() + nonEmpty(font, "spacingType", S("em")).String())
}

// bg is render_background( $background, $css ): its properties on the current selector.
func (c *CSS) bg(background V) {
	if !background.IsArray() || Empty(background) {
		return
	}
	kind := nonEmpty(background, "type", S("color")).String()
	color := V{}
	if v := background.Get("color"); Truthy(v) {
		color = v
		if strings.Contains(v.String(), "palette") {
			color = S("var(--global-" + v.String() + ")")
		}
	}
	image := background.Get("image")
	switch {
	case kind == "image" && image.K != Null:
		url := nonEmpty(image, "url", S(""))
		if !Truthy(url) {
			c.prop("background-color", color)
			return
		}
		position := S("center")
		pos := image.Get("position")
		if x, y := pos.Get("x"), pos.Get("y"); pos.IsArray() && x.IsNumeric() && y.IsNumeric() {
			position = S(F(num(x)*100).String() + "% " + F(num(y)*100).String() + "%")
		}
		c.prop("background-color", color)
		c.prop("background-image", url)
		c.prop("background-repeat", nonEmpty(image, "repeat", S("")))
		c.prop("background-position", position)
		c.prop("background-size", nonEmpty(image, "size", S("")))
		c.prop("background-attachment", nonEmpty(image, "attachment", S("")))
	case kind == "gradient" && Truthy(background.Get("gradient")):
		c.prop("background", background.Get("gradient"))
	default:
		c.prop("background", color)
	}
}

// renderBorder is render_border( $border, $inherit ).
func renderBorder(border, inherit V) V {
	if !border.IsArray() || Empty(border) {
		return B(false)
	}
	style := nonEmpty(border, "style", S(""))
	if style.Is("") {
		style = nonEmpty(inherit, "style", S(""))
	}
	if style.Is("") {
		return B(false)
	}
	return S(nonEmpty(border, "width", S("0")).String() + nonEmpty(border, "unit", S("px")).String() + " " +
		style.String() + " " + renderColor(nonEmpty(border, "color", S("transparent"))).String())
}

// border is render_border() without a border to inherit from.
func border(b V) V { return renderBorder(b, none) }

// headerResponsiveBorder is render_header_responsive_border(): a device's
// border, its style, unit and color falling back to the larger devices'.
func headerResponsiveBorder(b V, device string) V {
	d := b.Get(device)
	if !b.IsArray() || Empty(b) || !d.IsArray() || !d.Isset("width") || !d.Get("width").IsNumeric() {
		return B(false)
	}
	desk, tab := b.Get("desktop"), b.Get("tablet")
	pick := func(k string, def V) V {
		switch device {
		case "tablet":
			def = nonEmpty(desk, k, def)
		case "mobile":
			def = nonEmpty(tab, k, nonEmpty(desk, k, def))
		}
		return nonEmpty(d, k, def)
	}
	style := nonEmpty(d, "style", S(""))
	if style.Is("") && device != "desktop" {
		style = pick("style", S(""))
	}
	if style.Is("") {
		return B(false)
	}
	return S(nonEmpty(d, "width", S("0")).String() + pick("unit", S("px")).String() + " " + style.String() + " " +
		renderColor(pick("color", S("transparent"))).String())
}

// responsiveBorder is render_responsive_border(): a style missing on a
// device is the larger devices' unless it is none.
func responsiveBorder(b V, device string) V {
	d := b.Get(device)
	if !b.IsArray() || Empty(b) || !d.IsArray() {
		return B(false)
	}
	style := nonEmpty(d, "style", S(""))
	if style.Is("") {
		inherited := func(from string) V {
			s := b.At(from, "style")
			if Truthy(s) && !s.Is("none") {
				return s
			}
			return S("")
		}
		switch device {
		case "tablet":
			style = inherited("desktop")
		case "mobile":
			if style = inherited("tablet"); style.Is("") {
				style = inherited("desktop")
			}
		}
		if style.Is("") {
			return B(false)
		}
	}
	return S(nonEmpty(d, "width", S("0")).String() + nonEmpty(d, "unit", S("px")).String() + " " + style.String() + " " +
		renderColor(nonEmpty(d, "color", S("transparent"))).String())
}

// sizeOf is the number and unit of a size setting, as render_size() and its variants read it.
func sizeOf(size V) (string, bool) {
	if !size.IsArray() || Empty(size) {
		return "", false
	}
	return nonEmpty(size, "size", S("0")).String() + nonEmpty(size, "unit", S("em")).String(), true
}

// renderSize is render_size().
func renderSize(size V) V {
	if s, ok := sizeOf(size); ok {
		return S(s)
	}
	return B(false)
}

// renderHalfSize is render_half_size().
func renderHalfSize(size V) V {
	if s, ok := sizeOf(size); ok {
		return S("calc(" + s + " / 2)")
	}
	return B(false)
}

// preferredValue is calculate_preferred_value_with_viewports().
func preferredValue(font V) string {
	min, max := nonEmpty(font, "minFontSize", S("")), nonEmpty(font, "maxFontSize", S(""))
	minW, maxW := nonEmpty(font, "minScreenSize", S("")), nonEmpty(font, "maxScreenSize", S(""))
	unit := font.Get("fontSizeUnit")
	if unit.K == Null {
		unit = S("px")
	}
	if !Truthy(min) || !Truthy(max) || !Truthy(minW) || !Truthy(maxW) {
		return ""
	}
	lo, hi, w1, w2 := num(min), num(max), num(minW), num(maxW)
	u := unit.String()
	if u == "px" {
		lo, hi, u = lo/16, hi/16, "rem"
	}
	var slope, intercept float64
	if u == "rem" || u == "em" {
		slope = 1600 * (hi - lo) / (w2 - w1)
		intercept = lo - (slope/1600)*w1
	} else {
		slope = (hi - lo) / (w2 - w1) * 100
		intercept = lo - (slope*w1)/100
	}
	return F(phpRound(intercept*10000)/10000).String() + u + " + " + F(phpRound(slope*10000)/10000).String() + "vw"
}

// phpRound is round() to an integer: halves away from zero.
func phpRound(f float64) float64 { return math.Round(f) }

// clampValue is generate_clamp_value().
func clampValue(font V) string {
	if !Same(font.Get("clamped"), B(true)) {
		return ""
	}
	unit := font.Get("fontSizeUnit")
	if unit.K == Null {
		unit = S("px")
	}
	min, max := font.Get("minFontSize"), font.Get("maxFontSize")
	if preferred := preferredValue(font); preferred != "" && Truthy(min) && Truthy(max) {
		return "clamp(" + min.String() + unit.String() + ", " + preferred + ", " + max.String() + unit.String() + ")"
	}
	return ""
}
