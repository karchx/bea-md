package utils

import "charm.land/glamour/v2"

func GlamourStyle(style string) glamour.TermRendererOption {
	if style == "auto" {
		return glamour.WithStandardStyle("dark")
	}
	return glamour.WithStylePath(style)
}
