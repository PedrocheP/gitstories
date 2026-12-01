package stats

import (
	"path"
	"strings"
)

// counted reports whether a file's lines should count towards line totals,
// languages and the biggest commit. Lock files, vendored code, build output,
// minified bundles and bulk data would otherwise dwarf the code you wrote.
func counted(p string) bool {
	p = strings.ToLower(p)
	base := path.Base(p)
	if ignoredNames[base] {
		return false
	}
	for _, dir := range ignoredDirs {
		if strings.HasPrefix(p, dir) || strings.Contains(p, "/"+dir) {
			return false
		}
	}
	for _, suf := range ignoredSuffixes {
		if strings.HasSuffix(base, suf) {
			return false
		}
	}
	return true
}

var ignoredNames = map[string]bool{
	"package-lock.json": true, "yarn.lock": true, "pnpm-lock.yaml": true,
	"bun.lockb": true, "bun.lock": true, "go.sum": true, "cargo.lock": true,
	"poetry.lock": true, "pipfile.lock": true, "composer.lock": true,
	"gemfile.lock": true, "uv.lock": true, "flake.lock": true, "pubspec.lock": true,
	"mix.lock": true, "packages.lock.json": true,
}

var ignoredDirs = []string{
	"node_modules/", "vendor/", "third_party/", "dist/", "build/",
	".next/", "__pycache__/", ".venv/", "venv/", "target/",
}

var ignoredSuffixes = []string{
	".min.js", ".min.css", ".map", ".lock", ".pb.go", "_generated.go",
	".csv", ".tsv", ".geojson", ".ipynb", ".svg", ".parquet", ".log",
}

// language maps a path to a language name, or "" when it is not code.
func language(p string) string {
	base := strings.ToLower(path.Base(p))
	if l, ok := langByName[base]; ok {
		return l
	}
	ext := path.Ext(base)
	if ext == "" {
		return ""
	}
	return langByExt[ext[1:]]
}

var langByName = map[string]string{
	"dockerfile": "Dockerfile", "containerfile": "Dockerfile",
	"makefile": "Makefile", "gnumakefile": "Makefile",
	"cmakelists.txt": "CMake", "justfile": "Just", "pkgbuild": "Shell",
}

var langByExt = map[string]string{
	"go": "Go",
	"py": "Python", "pyi": "Python",
	"js": "JavaScript", "mjs": "JavaScript", "cjs": "JavaScript", "jsx": "JavaScript",
	"ts": "TypeScript", "mts": "TypeScript", "cts": "TypeScript", "tsx": "TypeScript",
	"rs": "Rust",
	"c":  "C", "h": "C",
	"cc": "C++", "cpp": "C++", "cxx": "C++", "hpp": "C++", "hh": "C++", "hxx": "C++",
	"cs": "C#", "java": "Java", "kt": "Kotlin", "kts": "Kotlin", "scala": "Scala",
	"swift": "Swift", "m": "Objective-C", "mm": "Objective-C",
	"rb": "Ruby", "php": "PHP", "pl": "Perl", "lua": "Lua", "r": "R",
	"dart": "Dart", "ex": "Elixir", "exs": "Elixir", "erl": "Erlang",
	"hs": "Haskell", "ml": "OCaml", "clj": "Clojure", "zig": "Zig", "nim": "Nim",
	"jl": "Julia", "v": "V", "sol": "Solidity", "gd": "GDScript",
	"sh": "Shell", "bash": "Shell", "zsh": "Shell", "fish": "Shell",
	"ps1":  "PowerShell",
	"html": "HTML", "htm": "HTML",
	"css": "CSS", "scss": "CSS", "sass": "CSS", "less": "CSS",
	"vue": "Vue", "svelte": "Svelte", "astro": "Astro",
	"sql": "SQL",
	"md":  "Markdown", "mdx": "Markdown",
	"qml": "QML", "glsl": "GLSL", "wgsl": "WGSL", "hlsl": "HLSL",
	"tf": "HCL", "hcl": "HCL", "nix": "Nix",
	"yaml": "YAML", "yml": "YAML", "toml": "TOML", "json": "JSON",
	"tex": "TeX", "typ": "Typst",
}
