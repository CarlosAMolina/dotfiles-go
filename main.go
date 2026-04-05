package main

import (
	"fmt"
	"os"
	"runtime"
)

func main() {
	var commands []string
	configs, err := LoadConfig("config.json")
	if err != nil {
		fmt.Printf("Failed to load config.json: %v\n", err)
		os.Exit(1)
	}
	for _, cfg := range configs {
		if !cfg.Run {
			continue
		}
		fmt.Printf("Running: %s - %s\n", cfg.Program, cfg.Description)
		commands = append(commands, "# " + cfg.Description)
		switch cfg.Program {
		case "gitconfig":
			gitConfigurator := &GitConfigurator{}
			gitConfigurator.Configure(&commands)
		case "tmux":
			switch runtime.GOOS {
			case "darwin":
				commands = append(commands, "brew install tmux")
			case "freebsd":
				commands = append(commands, "sudo pkg install -y tmux")
			case "linux":
				commands = append(commands, "sudo apt install -y tmux")
			default:
				fmt.Println("Unsupported OS")
				os.Exit(1)
			}
		default:
			fmt.Printf("Unknown program: %s\n", cfg.Program)
			os.Exit(1)
		}
	}
	err = saveFile(&commands)
	if err != nil {
		fmt.Printf("Failed to create script: %v\n", err)
		os.Exit(1)
	}
}

func saveFile(commands *[]string) error {
	scriptPath := "setup"
	f, err := os.Create(scriptPath)
	if err != nil {
		return err
	}
	defer f.Close()
	f.WriteString("#!/bin/bash\nset -e\n")
	for _, cmd := range *commands {
		f.WriteString(cmd + "\n")
	}
	fmt.Printf("Script generated: %s\n", scriptPath)
	return nil
}
