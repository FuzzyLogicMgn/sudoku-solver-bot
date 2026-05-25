package main

import (
	"fmt"
	"strings"
)

func PrintSideBySide(str1, str2 fmt.Stringer) string {
	s1 := ""
	if str1 != nil {
		s1 = str1.String()
	}
	s2 := ""
	if str2 != nil {
		s2 = str2.String()
	}

	lines1 := strings.Split(s1, "\n")
	lines2 := strings.Split(s2, "\n")
	n := max(len(lines1), len(lines2))
	sb := strings.Builder{}
	for i := 0; i < n; i++ {
		line1 := ""
		if i < len(lines1) {
			line1 = lines1[i]
		}
		line2 := ""
		if i < len(lines2) {
			line2 = lines2[i]
		}
		sb.WriteString(line1)
		sb.WriteString("    ")
		sb.WriteString(line2)
		sb.WriteRune('\n')
	}
	return sb.String()
}

func max(a, b int) int {
	if a < b {
		return b
	}
	return a
}
