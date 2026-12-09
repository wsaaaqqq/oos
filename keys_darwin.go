//go:build darwin

package main

// altKeyLabel is how the Alt/Meta modifier is spelled in this platform's UI
// hints. macOS keyboards label the key "Option".
const altKeyLabel = "Opt"

// optionAliases maps the composed characters macOS terminals produce for
// Option+letter when "Option Key Sends" is left at Normal (iTerm2 default,
// Terminal.app without "Use Option as Meta") to the shortcut letter.
// Without this, Option+Q/S/M would just be typed into the search filter.
// US layout values: Opt+Q=œ, Opt+Shift+Q=Œ, Opt+S=ß, Opt+M=µ.
var optionAliases = map[rune]rune{
	'œ': actCopy,
	'Œ': actCopy,
	'ß': actQuestions,
	'µ': actMonitor,
}
