package global

import (
	"fmt"
	"testing"
)

func TestGenerateRandomString(t *testing.T) {
	fmt.Println("Test: 8 chars")
	fmt.Println(GenerateRandomString(8))
	fmt.Println("Test: 10 chars")
	fmt.Println(GenerateRandomString(10))
	fmt.Println("Test: 15 chars")
	fmt.Println(GenerateRandomString(15))
	fmt.Println("Test: 30 chars")
	fmt.Println(GenerateRandomString(30))
}

func TestPhasedStartup(t *testing.T) {
	fmt.Printf("%c", PhasedStartupString()[1])
}
