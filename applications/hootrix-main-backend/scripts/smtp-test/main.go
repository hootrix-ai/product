// 本地 SMTP 联调：在 hootrix-main-backend 目录执行
//   go run ./scripts/smtp-test -env local you@example.com
package main

import (
	"fmt"
	"os"

	"hootrix-main-backend/internal/config"
	"hootrix-main-backend/service/sitemail"
)

func main() {
	env := "local"
	to := ""
	args := os.Args[1:]
	if len(args) >= 1 && args[0] != "" {
		env = args[0]
	}
	if len(args) >= 2 {
		to = args[1]
	}
	if to == "" {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/smtp-test local <to-email>")
		os.Exit(1)
	}

	config.Parse(env)
	fmt.Println("Configured:", sitemail.Configured())
	err := sitemail.Send(to, "Hootrix SMTP test", "<p>SMTP test OK</p>", "html")
	if err != nil {
		fmt.Println("FAILED:", err)
		os.Exit(1)
	}
	fmt.Println("OK: sent to", to)
}
