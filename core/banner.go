package core

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
)

const (
	VERSION = "3.0.2"
)

func putAsciiArt(s string) {
	for _, c := range s {
		d := string(c)
		switch string(c) {
		case "#":
			color.Set(color.BgGreen)
			d = " "
		case "@":
			color.Set(color.BgBlack)
			d = " "
		case ":":
			color.Set(color.BgWhite)
			d = " "
		case "$":
			color.Set(color.BgYellow)
			d = " "
		case "/":
			color.Set(color.BgBlue)
			d = " "
		case " ":
			color.Unset()
		}
		fmt.Print(d)
	}
	color.Unset()
}

func printLogo(s string) {
	for _, c := range s {
		d := string(c)
		switch string(c) {
		case "_":
			color.Set(color.FgWhite)
		case "\n":
			color.Unset()
		default:
			color.Set(color.FgHiBlack)
		}
		fmt.Print(d)
	}
	color.Unset()
}

func printUpdateName() {
    nameClr := color.New(color.FgHiRed)
    txt := nameClr.Sprintf("                            - --  Love Phishing   -- But don't be evil - --  ")
    fmt.Fprintf(color.Output, "%s\n", txt)
}

func printOneliner1() {
	handleClr := color.New(color.FgHiBlue)
	textClr := color.New(color.FgHiBlack)
	spc := strings.Repeat(" ", 10-len(VERSION))
	txt := textClr.Sprintf("                 Made by  (") + handleClr.Sprintf("Green Proxy Team") + textClr.Sprintf(")") + textClr.Sprintf(", Telegram (") + handleClr.Sprintf("@greenproxyhostBot") + textClr.Sprintf(")")
	fmt.Fprintf(color.Output, "%s\n", txt)
	fmt.Println(color.New(color.FgGreen).Sprint("I do not promote hacking or the use of my tools for malicious purposes."))
	fmt.Println(spc) // use the spc variable here
}
func printOneliner2() {
    versionClr := color.New(color.FgGreen)
    textClr := color.New(color.FgHiBlack)
    versionText := textClr.Sprintf("                         version ") + versionClr.Sprintf("%s", VERSION)
    fmt.Fprintf(color.Output, "%s", versionText)
    nameClr := color.New(color.FgBlue)
    nameText := nameClr.Sprintf("  (Office 365)")
    fmt.Fprintf(color.Output, "%s\n", nameText)
}

func Banner() {
	fmt.Println()
	putAsciiArt("                                                                                                  ")
	fmt.Println()
	putAsciiArt("                                            $#####$                                               ")
	fmt.Println()
	putAsciiArt("                                         /##########/                                             ")
	fmt.Println()
	putAsciiArt("                                       $###############$                                          ")
	fmt.Println()
	putAsciiArt("                                     $###################$                                        ")
	fmt.Println()
	putAsciiArt("                                    /######################/                                      ")
	fmt.Println()
	putAsciiArt("                                   /#########################/                                    ")
	fmt.Println()
	putAsciiArt("                                  /###########################/                                   ")
	fmt.Println()
	putAsciiArt("                                 /#########/$:::::::$/#########/                                  ")
	fmt.Println()
	putAsciiArt("                                /#######/:::::::::::::::/#######$                                 ")
	fmt.Println()
	putAsciiArt("                               $######/:::::::::::::::::::/######$                                ")
	fmt.Println()
	putAsciiArt("                              /######/::::::::::::::::::::::######/                               ")
	fmt.Println()
	putAsciiArt("                              $######$$$$$$$$/$::::::$/$$$$$$$####$                               ")
	fmt.Println()
	putAsciiArt("                              /#####/$$$####/::::::::/####$$$/####/                               ")
	fmt.Println()
	putAsciiArt("                              /#####:::::/#: :::::::: :#/::::/####/                               ")
	fmt.Println()
	putAsciiArt("                              /####/::::::::::::::::::::::::://###/                               ")
	fmt.Println()
	putAsciiArt("                              /####/:::::::::::::::::::::::::////#$                               ")
	fmt.Println()
	putAsciiArt("                              $###//$:::::::::::::::::::::::$/####                                ")
	fmt.Println()
	putAsciiArt("                               $####/$::::::::::::::::::::::$/###$                                ")
	fmt.Println()
	putAsciiArt("                                /###//$:::::::::::::::::::$///##/                                 ")
	fmt.Println()
	putAsciiArt("                              /#######//::::::::::::::::://///#/                                  ")
	fmt.Println()
	putAsciiArt("                            /##########///::::::::::::://////####$                                ")
	fmt.Println()
	putAsciiArt("                         /###############/////::::::///    //########/                            ")
	fmt.Println()
	putAsciiArt("                        /#################  $/######/$    /############/                          ")
	fmt.Println()
	putAsciiArt("                       /##################  #########$   /##############/                         ")
	fmt.Println()
	putAsciiArt("                      /###################  #########   /################                         ")
	fmt.Println()
	putAsciiArt("                      ####################  ########   /#################/                        ")
	fmt.Println()
	putAsciiArt("                     /#####################  ########$ /##################                        ")
	fmt.Println()
	putAsciiArt("                     /######################/########$$  /################/                       ")
	fmt.Println()
	putAsciiArt("                     ######################$$##########    /###############                       ")
	fmt.Println()
	putAsciiArt("                    /####################################### /#############/                      ")
	fmt.Println()
	putAsciiArt("                    /########################################//#############                      ")
	fmt.Println()
	putAsciiArt("                    ########################################################/                     ")
	fmt.Println()
	putAsciiArt("                    ######//////////////////////////////////////////////////#                     ")
	fmt.Println()
	putAsciiArt("                    #####/                                                   /                    ")
	fmt.Println()
	putAsciiArt("                    /#####/                      .;'                        /#                    ")
	fmt.Println()
	putAsciiArt("                    #####$/               .'`  `-'  ``.                    /$#                    ")
	fmt.Println()
	putAsciiArt("                    #####/               ;   Green Proxy  ;                       /#                     ")
	fmt.Println()
	putAsciiArt("                    /#####/                `.__.-.__;                      /$                     ")
	fmt.Println()
	putAsciiArt("                     /####/                                               /$/                     ")
	fmt.Println()
	putAsciiArt("                       /###/                                                                      ")
	fmt.Println()
	putAsciiArt("                          /$/                                                                     ")
	fmt.Println()
	fmt.Println()

printLogo(`  /$$$$$$                                                                           /$$$$$$$              /$$    `)
fmt.Println()
printLogo(` /$$__  $$                                                                        | $$__  $$            | $$    `)
fmt.Println()
printLogo(` | $$  \__/  /$$$$$$   /$$$$$$   /$$$$$$  /$$$$$$$                 | $$  \ $$  /$$$$$$  /$$$$$$ `)
fmt.Println()
printLogo(` | $$ /$$$$ /$$__  $$ /$$__  $$ /$$__  $$| $$__  $$                | $$$$$$$  /$$__  $$|_  $$_/ `)
fmt.Println()	
printLogo(` | $$|_  $$| $$  \__/| $$$$$$$$| $$$$$$$$| $$  \ $$            | $$__  $$| $$  \ $$  | $$   `)
fmt.Println()	
printLogo(` | $$  \ $$| $$      | $$_____/| $$_____/| $$  | $$           | $$  \ $$| $$  | $$  | $$ /$$ `)
fmt.Println()
printLogo(` |  $$$$$$/| $$      |  $$$$$$$|  $$$$$$$| $$  | $$          | $$$$$$$/|  $$$$$$/  |  $$$$/ `)
fmt.Println()
printLogo(`  \______/ |__/       \_______/ \_______/|__/  |__/           |_______/  \______/    \___/   `)
fmt.Println()

	printUpdateName()
	fmt.Println()
	printOneliner1()
	fmt.Println()
	printOneliner2()
	fmt.Println()
	fmt.Println()

}
