package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

type Event struct {
	Type    string  `json:"type"`
	Repo    Repo    `json:"repo"`
	Payload Payload `json:"payload"`
}

type Repo struct {
	Name string `json:"name"`
}

type Payload struct {
	Action string `json:"action"`
	Issue  *Issue `json:"issue"`
}

type Issue struct {
	Title string `json:"title"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <username>")
		os.Exit(1)
	}

	username := os.Args[1]
	url := fmt.Sprintf("https://api.github.com/users/%s/events", username)

	response, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		log.Fatalf("GitHub API returned status: %d", response.StatusCode)
	}

	var events []Event
	if err := json.NewDecoder(response.Body).Decode(&events); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Output:")
	for _, event := range events {
		switch event.Type {
		case "PushEvent":
			fmt.Printf("- Pushed commits to %s\n", event.Repo.Name)
		case "IssuesEvent":
			action := event.Payload.Action
			fmt.Printf("- %s an issue in %s\n", capitalize(action), event.Repo.Name)
		case "WatchEvent":
			fmt.Printf("- Starred %s\n", event.Repo.Name)
		case "ForkEvent":
			fmt.Printf("- Forked %s\n", event.Repo.Name)
		case "CreateEvent":
			fmt.Printf("- Created %s\n", event.Repo.Name)
		case "IssueCommentEvent":
			fmt.Printf("- Commented on an issue in %s\n", event.Repo.Name)
		}
	}
}

func capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	return string(s[0]-32) + s[1:]
}
