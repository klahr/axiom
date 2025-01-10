package log

import (
	"fmt"
	"os"
)

const (
	Reset = "\033[0m"
	Bold  = "\033[1m"
	Red   = "\033[31m"
	White = "\033[37m"
)

func Error(msg string) {
	fmt.Printf("%s%saxiom:%s %s%serror:%s %s\n",
		Bold, White, Reset,
		Bold, Red, Reset,
		msg,
	)
	os.Exit(1)
}

func FatalError(msg string) {
	fmt.Printf("%s%saxiom:%s %s%sfatal error:%s %s\n",
		Bold, White, Reset,
		Bold, Red, Reset,
		msg,
	)
	os.Exit(1)
}
