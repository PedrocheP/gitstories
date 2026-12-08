package tui

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestStripTOMLComment(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"no comment", `green = "#a6e3a1"`, `green = "#a6e3a1"`},
		{"full-line comment", `# just a note`, ``},
		{"indented full-line comment", `   # note`, ``},
		{"double-quoted hex with comment", `green = "#a6e3a1" # catppuccin`, `green = "#a6e3a1"`},
		{"single-quoted hex with comment", `green = '#9ece6a' # tokyo`, `green = '#9ece6a'`},
		{"comment glued to value", `green = "#a6e3a1"#x`, `green = "#a6e3a1"`},
		{"0x value with comment", `background = "0x1a1b26" # bg`, `background = "0x1a1b26"`},
		{"bare value with comment", `green = nope # x`, `green = nope`},
		{"hash inside double quotes only", `name = "a # b"`, `name = "a # b"`},
		{"hash inside single quotes with comment", `name = 'a # b' # c`, `name = 'a # b'`},
		{"single quote inside double quotes", `name = "it's #1" # c`, `name = "it's #1"`},
		{"double quote inside single quotes", `name = 'say "#1"' # c`, `name = 'say "#1"'`},
		{"escaped quote in basic string", `name = "a \" # b" # c`, `name = "a \" # b"`},
		{"backslash in literal string is not an escape", `name = 'C:\' # c`, `name = 'C:\'`},
		{"section with comment", `[colors.normal] # base`, `[colors.normal]`},
		{"section without comment", `[colors.normal]`, `[colors.normal]`},
		{"section with comment glued", `[colors.normal]#base`, `[colors.normal]`},
		{"empty", ``, ``},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := stripTOMLComment(tc.in); got != tc.want {
				t.Fatalf("stripTOMLComment(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestReadFlatTOMLComments(t *testing.T) {
	tests := []struct {
		name, in string
		want     map[string]string
	}{
		{"double-quoted hex, inline comment", "green = \"#a6e3a1\" # catppuccin\n", map[string]string{"green": "#a6e3a1"}},
		{"single-quoted hex, inline comment", "green = '#a6e3a1' # x\n", map[string]string{"green": "#a6e3a1"}},
		{"hex no comment", "green = \"#a6e3a1\"\n", map[string]string{"green": "#a6e3a1"}},
		{"0x quoted, inline comment", "bg = \"0x1a1b26\" # bg\n", map[string]string{"bg": "0x1a1b26"}},
		{"0x bare, inline comment", "bg = 0x1a1b26 # bg\n", map[string]string{"bg": "0x1a1b26"}},
		{"bare no comment", "bg = 0x1a1b26\n", map[string]string{"bg": "0x1a1b26"}},
		{"full-line comments", "# top\n  # indented\ngreen = \"#a6e3a1\"\n", map[string]string{"green": "#a6e3a1"}},
		{"section with comment", "[colors.normal] # base\ngreen = \"#a6e3a1\" # g\n", map[string]string{"colors.normal.green": "#a6e3a1"}},
		{"section without comment", "[colors.normal]\ngreen = \"#a6e3a1\"\n", map[string]string{"colors.normal.green": "#a6e3a1"}},
		{"hash inside quotes is kept", "name = \"a # b\" # c\n", map[string]string{"name": "a # b"}},
		{"no trailing comment, spaces", "  green   =   \"#a6e3a1\"  \n", map[string]string{"green": "#a6e3a1"}},
		{"CRLF line endings", "green = \"#a6e3a1\" # c\r\n", map[string]string{"green": "#a6e3a1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "x.toml")
			if err := os.WriteFile(p, []byte(tc.in), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := readFlatTOML(p)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

const (
	colorsPlain = `mode = "dark"
accent = "#798186"
foreground = "#cacccc"
background = "#101315"
red = "#f38ba8"
green = "#a6e3a1"
blue = "#89b4fa"
magenta = "#f5c2e7"
`
	colorsCommented = `# Catppuccin-ish theme
mode = "dark" # dark or light
accent = "#798186" # a grey
foreground = "#cacccc" # text
background = '#101315' # bg
red = "#f38ba8" # red
green = "#a6e3a1" # catppuccin green
blue = "#89b4fa"# glued comment
magenta = "#f5c2e7"   # pink
`
	alacrittyPlain = `[colors.primary]
background = "0x1a1b26"
foreground = "0xa9b1d6"
[colors.normal]
red = "#f7768e"
green = '#9ece6a'
blue = "#7aa2f7"
magenta = 0xbb9af7
[colors.bright]
black = "#414868"
`
	alacrittyCommented = `# Tokyo Night
[colors.primary] # main
background = "0x1a1b26" # bg
foreground = "0xa9b1d6" # fg

[colors.normal] # base
red = "#f7768e" # red
green = '#9ece6a' # green
blue = "#7aa2f7" # blue
magenta = 0xbb9af7 # magenta
[colors.bright]# bright
black = "#414868" # grey
`
)

func TestLoadThemeInlineComments(t *testing.T) {
	env := func(home string) func(string) string {
		return func(k string) string {
			if k == "HOME" {
				return home
			}
			return ""
		}
	}
	load := func(t *testing.T, rel, content string) Theme {
		t.Helper()
		home := t.TempDir()
		write(t, filepath.Join(home, rel), content)
		return LoadTheme(env(home))
	}
	samples := []struct {
		name, rel, plain, commented string
	}{
		{"colors.toml", ".local/state/omarchy/current/theme/colors.toml", colorsPlain, colorsCommented},
		{"alacritty.toml", ".config/omarchy/current/theme/alacritty.toml", alacrittyPlain, alacrittyCommented},
	}
	for _, s := range samples {
		t.Run(s.name, func(t *testing.T) {
			want := load(t, s.rel, s.plain)
			if want.Name != "omarchy" {
				t.Fatalf("comment-free sample should load, got %s", want.Name)
			}
			got := load(t, s.rel, s.commented)
			if got.Name != "omarchy" {
				t.Fatalf("commented sample fell back to %s", got.Name)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("commented theme differs:\n got %+v\nwant %+v", got, want)
			}
		})
	}
}
