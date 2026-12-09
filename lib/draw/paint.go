package draw

import (
	"fmt"
	"strconv"
	"strings"
)

var ansiNames = map[string]int{
	"black": 30, "red": 31, "green": 32, "yellow": 33, "blue": 34, "magenta": 35, "cyan": 36, "white": 37,
	"gray": 90, "grey": 90,
	"bright-black": 90, "bright-red": 91, "bright-green": 92, "bright-yellow": 93,
	"bright-blue": 94, "bright-magenta": 95, "bright-cyan": 96, "bright-white": 97,
}

// Paint returns text in a colour, as ANSI codes, for use inside a frame's
// rows (or on stderr): Paint("O", "red"), Paint("#", "#e06c75"),
// Paint(".", "dim"). Several styles combine with spaces: "bold red". A
// style it does not know leaves the text as it is: drawing never fails a
// solution. In a palette any CSS colour works; here only what ANSI can say.
func Paint(text, style string) string {
	codes := sgr(style)
	if codes == "" {
		return text
	}
	return "\x1b[" + codes + "m" + text + "\x1b[0m"
}

func sgr(style string) string {
	var codes []string
	for s := range strings.FieldsSeq(strings.ToLower(style)) {
		code, named := ansiNames[s]
		switch {
		case s == "bold":
			codes = append(codes, "1")
		case s == "dim":
			codes = append(codes, "2")
		case named:
			codes = append(codes, strconv.Itoa(code))
		case len(s) == 7 && s[0] == '#':
			v, err := strconv.ParseUint(s[1:], 16, 32)
			if err != nil {
				continue
			}
			codes = append(codes, fmt.Sprintf("38;2;%d;%d;%d", v>>16&0xff, v>>8&0xff, v&0xff))
		}
	}
	return strings.Join(codes, ";")
}
