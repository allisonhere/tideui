package tideui

import (
	"reflect"
	"testing"

	"github.com/allisonhere/tideui/theme"
)

// Theme and theme.Theme must keep the same fields, and converting between them
// must not drop one.
func TestThemeConvertsToPaletteAndBack(t *testing.T) {
	var full Theme
	v := reflect.ValueOf(&full).Elem()
	for i := range v.NumField() {
		v.Field(i).SetString(v.Type().Field(i).Name)
	}
	p := reflect.ValueOf(full.palette())
	if p.NumField() != v.NumField() {
		t.Fatalf("theme.Theme has %d fields, Theme has %d", p.NumField(), v.NumField())
	}
	for i := range v.NumField() {
		name := v.Type().Field(i).Name
		if f := p.FieldByName(name); !f.IsValid() || f.String() != name {
			t.Errorf("palette() lost %s", name)
		}
	}
	if got := fromPalette(full.palette()); got != full {
		t.Errorf("round trip changed the theme: %+v", got)
	}
	if len(BuiltinThemes) != len(theme.Builtin) {
		t.Errorf("%d themes here, %d in package theme", len(BuiltinThemes), len(theme.Builtin))
	}
}
