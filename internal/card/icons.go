package card

import "github.com/PedrocheP/gitstories/internal/stats"

// personaIconSVG returns a 28x28 crisp vector SVG icon translated to (x, y)
// using var(--accent) stroke/fill.
func personaIconSVG(id string, x, y int) string {
	switch id {
	case stats.PersonaNightOwl:
		// Crescent moon + small star
		return `<g transform="translate(` + itoa(x) + `,` + itoa(y) + `)">` +
			`<path d="M19.5 16.8A8.5 8.5 0 0 1 11.2 4.5a8.5 8.5 0 1 0 11.3 11.3 8.2 8.2 0 0 1-3 .999Z" fill="var(--accent)" fill-opacity="0.18" stroke="var(--accent)" stroke-width="1.8" stroke-linejoin="round"/>` +
			`<path d="M21 5v4M19 7h4" stroke="var(--accent)" stroke-width="1.7" stroke-linecap="round"/>` +
			`</g>`
	case stats.PersonaEarlyBird:
		// Sunrise over horizon
		return `<g transform="translate(` + itoa(x) + `,` + itoa(y) + `)">` +
			`<path d="M4 20h20M7 16a7 7 0 0 1 14 0" fill="none" stroke="var(--accent)" stroke-width="1.8" stroke-linecap="round"/>` +
			`<path d="M14 4v3M6.9 8.9l2.1 2.1M21.1 8.9L19 11" stroke="var(--accent)" stroke-width="1.8" stroke-linecap="round"/>` +
			`<path d="M10 16a4 4 0 0 1 8 0Z" fill="var(--accent)" fill-opacity="0.22"/>` +
			`</g>`
	case stats.PersonaWeekendWarrior:
		// Calendar badge with weekend highlight
		return `<g transform="translate(` + itoa(x) + `,` + itoa(y) + `)">` +
			`<rect x="4" y="6" width="20" height="17" rx="3" fill="var(--accent)" fill-opacity="0.14" stroke="var(--accent)" stroke-width="1.8"/>` +
			`<path d="M4 11h20M9 4v4M19 4v4" stroke="var(--accent)" stroke-width="1.8" stroke-linecap="round"/>` +
			`<rect x="15.5" y="14" width="5" height="5" rx="1" fill="var(--accent)"/>` +
			`</g>`
	case stats.PersonaStreakMachine:
		// Lightning bolt
		return `<g transform="translate(` + itoa(x) + `,` + itoa(y) + `)">` +
			`<path d="M15.5 3 6.5 15.5h6.5L11.5 25l10-13h-6.5L15.5 3Z" fill="var(--accent)" fill-opacity="0.22" stroke="var(--accent)" stroke-width="1.8" stroke-linejoin="round"/>` +
			`</g>`
	case stats.PersonaCodeSurgeon:
		// Code brackets + slash
		return `<g transform="translate(` + itoa(x) + `,` + itoa(y) + `)">` +
			`<path d="M9.5 8 4 14l5.5 6M18.5 8 24 14l-5.5 6M15.5 6.5l-3 15" fill="none" stroke="var(--accent)" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"/>` +
			`</g>`
	default:
		// Steady Shipper: pulse / ship rhythm
		return `<g transform="translate(` + itoa(x) + `,` + itoa(y) + `)">` +
			`<circle cx="14" cy="14" r="10" fill="var(--accent)" fill-opacity="0.14" stroke="var(--accent)" stroke-width="1.8"/>` +
			`<path d="M6.5 14.5h3.5l2-4.5 3.5 8 2-3.5h4" fill="none" stroke="var(--accent)" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>` +
			`</g>`
	}
}
