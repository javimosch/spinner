package main
import "fmt"
func main() {
	frames := []string{"⠋","⠙","⠹","⠸","⠼","⠴","⠦","⠧","⠇","⠏"}
	for i:=0; i<100; i++ {
		fmt.Printf("\r%s", frames[i%len(frames)])
	}
	fmt.Println("\r ")
}
