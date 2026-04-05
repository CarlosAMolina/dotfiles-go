package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type GitConfigurator struct {}

func (g *GitConfigurator) Configure(commands *[]string) {
	fmt.Print("Enter your email to create a new SSH key for GitHub: ")
	reader := bufio.NewReader(os.Stdin)
	email, _ := reader.ReadString('\n')
	email = strings.TrimSpace(email)
	sshKeyPath := "$HOME/.ssh/id_ed25519"
	*commands = append(*commands, fmt.Sprintf("ssh-keygen -t ed25519 -N '' -C '%s' -f '%s'", email, sshKeyPath))
	*commands = append(*commands, "ssh-agent -s")
	*commands = append(*commands, fmt.Sprintf("ssh-add %s", sshKeyPath))
	*commands = append(*commands, "echo 'Copy the following passphrase and save it in your GitHub account (https://github.com/settings/keys)'")
	*commands = append(*commands, fmt.Sprintf("cat %s.pub", sshKeyPath))
	*commands = append(*commands, "read -p 'Press Enter to continue when the passphrase is stored'")
}
