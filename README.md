# GitHub Activity CLI

A command-line tool to fetch and display recent GitHub activity for any user using the GitHub API.

Project URL: https://roadmap.sh/projects/github-user-activity

## Features

- Fetches recent activity from GitHub's public events API
- Displays different types of GitHub events in a clean, readable format
- Supports multiple event types:
  - Push events
  - Issue creation and comments
  - Repository starring
  - Repository forking
  - Repository creation

## Prerequisites

- Go 1.16 or higher

## Installation

1. Clone the repository:
```bash
git clone https://github.com/yourusername/github-activity-cli.git
cd github-activity-cli
```

2. Build the project:
```bash
go build -o github-activity
```

## Usage

Run the CLI with a GitHub username:
```bash
./github-activity <username>
```

### Example
```bash
./github-activity kamranahmedse
```

**Output:**
```
Output:
- Pushed commits to kamranahmedse/developer-roadmap
- Starred kamranahmedse/claude-queue
- Closed an issue in kamranahmedse/driver.js
- Commented on an issue in kamranahmedse/driver.js
- Created kamranahmedse/timelang
```

## How It Works

1. The tool makes a GET request to GitHub's public events API:
```
   https://api.github.com/users/<username>/events
```

2. It parses the JSON response and extracts relevant event information

3. Events are formatted and displayed in a human-readable format

## Event Types Supported

| Event Type | Description | Example Output |
|------------|-------------|----------------|
| PushEvent | User pushed commits | `- Pushed commits to repo/name` |
| WatchEvent | User starred a repository | `- Starred repo/name` |
| IssuesEvent | User opened/closed an issue | `- Opened an issue in repo/name` |
| ForkEvent | User forked a repository | `- Forked repo/name` |
| CreateEvent | User created a repository | `- Created repo/name` |
| IssueCommentEvent | User commented on an issue | `- Commented on an issue in repo/name` |

## Error Handling

The tool handles common errors:
- Missing username argument
- Invalid GitHub username
- Network connection issues
- API rate limiting

## API Rate Limits

GitHub's public API has the following rate limits:
- **Unauthenticated requests:** 60 requests per hour
- **Authenticated requests:** 5,000 requests per hour

This tool uses unauthenticated requests, which is sufficient for occasional use.

## Future Enhancements

- [ ] Add authentication support for higher rate limits
- [ ] Display commit count for push events
- [ ] Add date/time filtering options
- [ ] Support for private events (requires authentication)
- [ ] Colorized output for better readability
- [ ] Export activity to different formats (JSON, CSV)

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is open source and available under the [MIT License](LICENSE).

## Author

Built as part of the [roadmap.sh backend projects](https://roadmap.sh/projects/github-user-activity).