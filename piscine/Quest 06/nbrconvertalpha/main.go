package main
import(
	"os"
	"github.com/01-edu/z01"
	"strconv"
)


func main() {
    upper := false
    start := 1 // start index for numbers

    // Check if the first argument is --upper
    if len(os.Args) > 1 && os.Args[1] == "--upper" {
        upper = true
        start = 2
    }

    for i := start; i < len(os.Args); i++ {
        n, err := strconv.Atoi(os.Args[i])
        if err != nil || n < 1 || n > 26 {
            z01.PrintRune(' ') // invalid input → print space
            continue
        }

        letter := 'a' + rune(n-1)
        if upper {
            letter = letter - 'a' + 'A'
        }

        z01.PrintRune(letter)
    }

    z01.PrintRune('\n') // newline at the end
}