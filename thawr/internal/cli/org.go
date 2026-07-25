package cli

import (
	"fmt"
	"os"

	"github.com/Hira-TechLabs/Thawr/internal/organization"
)

func orgCommand(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  thawr org create <name>")
		return
	}

	switch args[0] {

	case "create":

		service := organization.NewService(".thawr")

		if err := service.Create(args[1]); err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}

		fmt.Println("Organization created:", args[1])

	default:
		fmt.Println("Unknown org command")
	}
}
