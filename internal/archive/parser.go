package archive

import (
	"encoding/json"
	"fmt"
	"strings"

	"os"

	"github.com/boymeetsblockchain/tweet-audit/internal/models"
)

type ArchiveParser struct {
	archivePath string
}

// NewParser creates a new ArchiveParser instance
func NewParser(path string) *ArchiveParser {
	return &ArchiveParser{
		archivePath: path,
	}
}

// ParseTweets reads and parses the Twitter archive tweets.js file
func (p *ArchiveParser) ParseTweets() ([]models.Tweet, error) {
	// 1. Read tweets.js file
	data, err := os.ReadFile(p.archivePath + "/tweets.js")
	if err != nil {
		return nil, fmt.Errorf("failed to read tweets.js: %w", err)
	}

	// 2. Remove JavaScript wrapper
	jsonData, err := p.removeJSWrapper(data)
	if err != nil {
		return nil, fmt.Errorf("failed to remove JS wrapper: %w", err)
	}

	// 3. Parse JSON
	var twitterData struct {
		Tweets []models.Tweet `json:"tweets"`
	}

	if err := json.Unmarshal(jsonData, &twitterData); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// 4. Convert to your Tweet struct (already done via JSON unmarshaling)
	// 5. Return slice of tweets
	return twitterData.Tweets, nil
}

// removeJSWrapper removes the JavaScript variable assignment wrapper from the tweets.js file
// Example: window.YTD.tweets.part0 = [ ... ]; -> [ ... ]
func (p *ArchiveParser) removeJSWrapper(data []byte) ([]byte, error) {
	content := string(data)

	// Find the position of the opening bracket
	startIdx := strings.Index(content, "[")
	if startIdx == -1 {
		return nil, fmt.Errorf("could not find start of JSON array")
	}

	// Find the position of the closing bracket (from the end)
	endIdx := strings.LastIndex(content, "]")
	if endIdx == -1 {
		return nil, fmt.Errorf("could not find end of JSON array")
	}

	// Extract the JSON array part and add the closing bracket back
	jsonContent := content[startIdx : endIdx+1]

	return []byte(jsonContent), nil
}
