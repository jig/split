package split

import (
	"strings"

	shlex "github.com/google/shlex"
)

func Cmd(lineCmd string) []string {
	res, err := shlex.Split(lineCmd)
	if err != nil {
		return strings.Split(lineCmd, " ")
	}
	return res
}
