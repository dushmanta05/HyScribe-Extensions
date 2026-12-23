// SPDX-License-Identifier: AGPL-3.0-or-later

package kd

import "strconv"

func init() {
	action("after_setup_theme", 10, 0, func([]V) { addEditorPalette() })
}

var paletteColors = [15][2]string{{"#2B6CB0", "Palette Color 1"}, {"#215387", "Palette Color 2"}, {"#1A202C", "Palette Color 3"},
	{"#2D3748", "Palette Color 4"}, {"#4A5568", "Palette Color 5"}, {"#718096", "Palette Color 6"}, {"#EDF2F7", "Palette Color 7"},
	{"#F7FAFC", "Palette Color 8"}, {"#ffffff", "Palette Color 9"}, {"#FfFfFf", "Palette Color Complement"},
	{"#13612e", "Palette Color Success"}, {"#1159af", "Palette Color Info"}, {"#b82105", "Palette Color Alert"},
	{"#f7630c", "Palette Color Warning"}, {"#f5a524", "Palette Color Rating"}}

// paletteDefaults is Kadence\Options\Component::palette_defaults(), as the source writes it.
func paletteDefaults() V {
	return once("palette_defaults", func() V {
		list := ""
		for i, c := range paletteColors {
			if i > 0 {
				list += ",\n\t\t\t\t"
			}
			list += `{"color":"` + c[0] + `","slug":"palette` + strconv.Itoa(i+1) + `","name":"` + c[1] + `"}`
		}
		s := `{"palette":[` + list + "],\n\t\t\t\t" + `"second-palette":[` + list + "],\n\t\t\t\t" +
			`"third-palette":[` + list + "],\n\t\t\t\t" + `"active":"palette"}`
		return applyFilters("kadence_global_palette_defaults", S(s))
	})
}

// palette is the decoded kadence_global_palette option, or the defaults.
func palette() V {
	return once("palette", func() V {
		raw := getOption("kadence_global_palette")
		if !Truthy(raw) {
			raw = paletteDefaults()
		}
		p, _ := DecodeJSON(raw.String())
		return p
	})
}

// PaletteOption is kadence()->palette_option( $subkey ).
func PaletteOption(subkey string) V {
	p := palette()
	active := S("palette")
	if a := p.Get("active"); p.IsArray() && Truthy(a) {
		active = a
	}
	active = applyFilters("kadence_active_palette", active)
	value := S("")
	if colors := p.Get(active.String()); p.IsArray() && colors.IsArray() {
		digits := ""
		for i := 0; i < len(subkey); i++ {
			if subkey[i] >= '0' && subkey[i] <= '9' {
				digits += subkey[i : i+1]
			}
		}
		item := colors.Get(strconv.FormatInt(S(digits).Int()-1, 10))
		if !item.IsArray() {
			item = NewArray()
		}
		if item.Get("slug").Is(subkey) {
			if subkey == "palette10" && item.Get("color").Is("#FfFfFf") {
				value = applyFilters("kadence_palette_complement_color",
					S("oklch(from var(--global-palette1) calc(l + 0.10 * (1 - l)) calc(c * 1.00) calc(h + 180) / 100%)"))
			} else {
				value = nonEmpty(item, "color", S(""))
			}
		}
	}
	value = applyFilters("kadence_palette_option", value, S(subkey))
	return applyFilters("kadence_site_palette_option", value, S(subkey))
}

var editorPalette = [15]string{"Accent", "Accent - alt", "Strongest text", "Strong Text", "Medium text", "Subtle Text",
	"Subtle Background", "Lighter Background", "White or offwhite", "Accent - Complement", "Notices - Success",
	"Notices - Info", "Notices - Alert", "Notices - Warning", "Notices - Rating"}

// addEditorPalette is the color palette component's action_add_editor_support().
func addEditorPalette() {
	colors := NewArray()
	for i, name := range editorPalette {
		n := strconv.Itoa(i + 1)
		colors.Push(Map("name", __(name), "slug", "theme-palette"+n, "color", PaletteOption("palette"+n)))
	}
	failed("add_theme_support", site.h.AddSupport("editor-color-palette", colors))
}
