package main

import (
	"fmt"

	"github.com/drillibit/gatorconfig/internal"
)

const defaultUserName = "Lane"

func main() {
	cfg, err := internal.Read()
	if err != nil {
		fmt.Printf("Failed to read config: %v", err)
	}
	if err := internal.SetUser(defaultUserName); err != nil {
		fmt.Printf("Failed to set user: %v", err)
	}
	fmt.Printf(cfg.Current_user_name)
	fmt.Printf(cfg.Db_url)
}