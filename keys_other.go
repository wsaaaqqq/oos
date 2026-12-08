//go:build !darwin

package main

// altKeyLabel is how the Alt/Meta modifier is spelled in this platform's UI
// hints. Windows and Linux keyboards label the key "Alt".
const altKeyLabel = "Alt"

// optionAliases is empty outside macOS: Alt always arrives as a Meta key.
var optionAliases = map[rune]rune{}
