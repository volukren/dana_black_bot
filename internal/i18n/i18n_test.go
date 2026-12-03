package i18n

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestCatalogComplete(t *testing.T) {
	if len(All) != len(catalog) {
		t.Fatalf("All has %d languages, catalog %d", len(All), len(catalog))
	}
	for _, l := range All {
		m, ok := catalog[l]
		if !ok {
			t.Errorf("%s: missing from catalog", l)
			continue
		}
		if m.plural == nil {
			t.Errorf("%s: plural rule is not set", l)
		}
		checkFilled(t, string(l), reflect.ValueOf(*m))
		for k := range en.Methods {
			if m.Methods[k] == "" {
				t.Errorf("%s: method %q is not translated", l, k)
			}
		}
		for k := range en.WeightClasses {
			if m.WeightClasses[k] == "" {
				t.Errorf("%s: weight class %q is not translated", l, k)
			}
		}
	}
}

func checkFilled(t *testing.T, path string, v reflect.Value) {
	t.Helper()
	switch v.Kind() {
	case reflect.String:
		if v.String() == "" {
			t.Errorf("%s is empty", path)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			f := v.Type().Field(i)
			if !f.IsExported() {
				continue
			}
			name := path + "." + f.Name
			if v.Type() == reflect.TypeFor[Plural]() && f.Name != "Other" {
				continue
			}
			checkFilled(t, name, v.Field(i))
		}
	case reflect.Slice, reflect.Map:
		if v.Len() == 0 {
			t.Errorf("%s is empty", path)
		}
	}
}

func TestFormats(t *testing.T) {
	for _, l := range All {
		m := Get(l)
		checks := map[string]string{
			"Reminder":       fmt.Sprintf(m.Reminder, "X", "Y"),
			"HoursMinutes":   fmt.Sprintf(m.HoursMinutes, "X", "Y"),
			"Defeated":       fmt.Sprintf(m.Defeated, "X", "Y"),
			"SegmentStarted": fmt.Sprintf(m.SegmentStarted, "X"),
			"EventFinished":  fmt.Sprintf(m.EventFinished, "X"),
			"Round":          fmt.Sprintf(m.Round, 3),
			"Women":          fmt.Sprintf(m.Women, "X"),
			"TimeShownIn":    fmt.Sprintf(m.TimeShownIn, "X"),
			"TzCurrent":      fmt.Sprintf(m.TzCurrent, "X"),
			"TzSet":          fmt.Sprintf(m.TzSet, "X"),
			"TzSaved":        fmt.Sprintf(m.TzSaved, "X"),
			"LangSet":        fmt.Sprintf(m.LangSet, "X"),
		}
		for n := 1; n <= 120; n++ {
			checks[fmt.Sprint("Hours ", n)] = m.Count(m.Hours, n)
			checks[fmt.Sprint("Minutes ", n)] = m.Count(m.Minutes, n)
		}
		for name, s := range checks {
			if strings.Contains(s, "%!") {
				t.Errorf("%s.%s: bad format: %s", l, name, s)
			}
		}
		if s := fmt.Sprintf(m.Reminder, "X", "Y"); !strings.Contains(s, "X") || !strings.Contains(s, "Y") {
			t.Errorf("%s.Reminder must use both arguments: %s", l, s)
		}
		if s := fmt.Sprintf(m.Defeated, "X", "Y"); !strings.Contains(s, "X") || !strings.Contains(s, "Y") {
			t.Errorf("%s.Defeated must use both arguments: %s", l, s)
		}
	}
}

func TestCount(t *testing.T) {
	cases := []struct {
		lang Lang
		n    int
		want string
	}{
		{Ru, 1, "1 минуту"}, {Ru, 2, "2 минуты"}, {Ru, 5, "5 минут"},
		{Ru, 11, "11 минут"}, {Ru, 21, "21 минуту"}, {Ru, 22, "22 минуты"},
		{En, 1, "1 minute"}, {En, 2, "2 minutes"},
		{Fr, 1, "1 minute"}, {Fr, 2, "2 minutes"},
		{Ar, 1, "دقيقة"}, {Ar, 2, "دقيقتين"}, {Ar, 3, "3 دقائق"}, {Ar, 11, "11 دقيقة"},
		{Zh, 5, "5分钟"},
	}
	for _, c := range cases {
		m := Get(c.lang)
		if got := m.Count(m.Minutes, c.n); got != c.want {
			t.Errorf("%s %d: got %q, want %q", c.lang, c.n, got, c.want)
		}
	}
}

func TestParse(t *testing.T) {
	cases := map[string]Lang{
		"ru": Ru, "RU": Ru, "pt-br": Pt, "pt_BR": Pt, "zh-hans": Zh, "zh-hant": Zh,
		"en-US": En, "id": Id, "in": Id, "ar": Ar,
	}
	for in, want := range cases {
		if got, ok := Parse(in); !ok || got != want {
			t.Errorf("%q: got %q, %v", in, got, ok)
		}
	}
	for _, bad := range []string{"", "it", "de", "xx-ru"} {
		if _, ok := Parse(bad); ok {
			t.Errorf("%q must not be supported", bad)
		}
	}
	if Get("it") != Get(Default) {
		t.Error("unknown language must fall back to Default")
	}
}
