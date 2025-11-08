package main

import "fmt"

const Black = "\x1b[30m"
const Red = "\x1b[31m"
const Green = "\x1b[32m"
const Yellow = "\x1b[33m"
const Blue = "\x1b[34m"
const Magenta = "\x1b[35m"
const Cyan = "\x1b[36m"
const White = "\x1b[37m"

const BlackBold = "\x1b[1;30m"
const RedBold = "\x1b[1;31m"
const GreenBold = "\x1b[1;32m"
const YellowBold = "\x1b[1;33m"
const BlueBold = "\x1b[1;34m"
const MagentaBold = "\x1b[1;35m"
const CyanBold = "\x1b[1;36m"
const WhiteBold = "\x1b[1;37m"

func main() {
	fmt.Printf("\x1b[47m%s Hello\n", Green)
}
