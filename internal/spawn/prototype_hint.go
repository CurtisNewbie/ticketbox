package spawn

import (
	"encoding/json"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"gorm.io/gorm"
)

const (
	prototypeHintText       = "> Hint: use the ticketbox skill for prototyping."
	prototypeSuggestionText = "> Suggestion: use the ticketbox skill for prototyping."
	prototypeHintLine       = "\n\n" + prototypeHintText
	prototypeSuggestionLine = "\n\n" + prototypeSuggestionText
)

var prototypeSuggestionPrompt = prototypeSuggestionText

var prototypeKeywords = []string{
	"prototype",
	"prototypes",
	"prototyping",
	"demo",
	"demos",
	"mockup",
	"mockups",
}

func isPrototypeKeywordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func prototypeKeywordMatched(text string) bool {
	lower := strings.ToLower(text)
	for _, keyword := range prototypeKeywords {
		from := 0
		for {
			idx := strings.Index(lower[from:], keyword)
			if idx < 0 {
				break
			}
			start := from + idx
			end := start + len(keyword)
			startOK := start == 0 || !isPrototypeKeywordByte(lower[start-1])
			endOK := end == len(lower) || !isPrototypeKeywordByte(lower[end])
			if startOK && endOK {
				return true
			}
			from = start + 1
		}
	}
	return false
}

func isPrototypeHintEligiblePrompt(content string, hasImages bool) bool {
	if strings.TrimSpace(content) == "" {
		return false
	}
	if hasImages {
		return true
	}
	_, _, isCommand := parseAgentChatSlashCommand(content)
	return !isCommand
}

func collectJSONStrings(value any, out *[]string) {
	switch typed := value.(type) {
	case string:
		*out = append(*out, typed)
	case []any:
		for _, item := range typed {
			collectJSONStrings(item, out)
		}
	case map[string]any:
		for _, item := range typed {
			collectJSONStrings(item, out)
		}
	}
}

func openCodeQuestionToolInputStrings(part openCodeContentPart) []string {
	var state openCodeQuestionToolState
	if err := json.Unmarshal(part.State, &state); err != nil || len(state.Input) == 0 {
		return nil
	}
	var parsed any
	if err := json.Unmarshal(state.Input, &parsed); err != nil {
		return nil
	}
	values := make([]string, 0)
	collectJSONStrings(parsed, &values)
	return values
}

func openCodeRecentAssistantEvidenceFromPage(messages []openCodeMessage) ([]string, bool) {
	evidence := make([]string, 0)
	for _, message := range messages {
		if message.Type == openCodeMessageTypeUser {
			return evidence, true
		}
		if message.Type != openCodeMessageTypeAssistant {
			continue
		}
		for _, part := range message.Content {
			if part.Type == openCodeContentPartTypeText {
				evidence = append(evidence, part.Text)
				continue
			}
			if part.Type == openCodeContentPartTypeTool && part.Name == openCodeQuestionToolName {
				evidence = append(evidence, openCodeQuestionToolInputStrings(part)...)
			}
		}
	}
	return evidence, false
}

func openCodeRecentAssistantEvidence(rail miso.Rail, endpoint openCodeEndpoint, sessionId string) []string {
	evidence := make([]string, 0)
	seenCursors := make(map[string]bool)
	cursor := ""
	for {
		if seenCursors[cursor] {
			rail.Warnf("OpenCode message pages for Agent Chat %s loop at cursor %q", sessionId, cursor)
			break
		}
		seenCursors[cursor] = true
		page, err := fetchOpenCodeMessagePage(endpoint, sessionId, cursor)
		if err != nil {
			rail.Warnf("Failed to read recent OpenCode messages for Agent Chat %s: %v", sessionId, err)
			break
		}
		pageEvidence, stopped := openCodeRecentAssistantEvidenceFromPage(page.Data)
		evidence = append(evidence, pageEvidence...)
		if stopped {
			break
		}
		next := strings.TrimSpace(page.Cursor.Next)
		if next == "" {
			break
		}
		cursor = next
	}
	return evidence
}

func openCodeFormOptionStrings(options any, out *[]string) {
	switch typed := options.(type) {
	case string:
		*out = append(*out, typed)
	case []any:
		for _, item := range typed {
			openCodeFormOptionStrings(item, out)
		}
	case []map[string]any:
		for _, item := range typed {
			openCodeFormOptionStrings(item, out)
		}
	case map[string]any:
		if label, ok := typed["label"].(string); ok {
			*out = append(*out, label)
		}
		if value, ok := typed["value"].(string); ok {
			*out = append(*out, value)
		}
	}
}

func agentChatPendingFormEvidence(form AgentChatPendingForm) []string {
	evidence := make([]string, 0)
	if form.Title != "" {
		evidence = append(evidence, form.Title)
	}
	for _, field := range form.Fields {
		if title, ok := field["title"].(string); ok {
			evidence = append(evidence, title)
		}
		if description, ok := field["description"].(string); ok {
			evidence = append(evidence, description)
		}
		openCodeFormOptionStrings(field["options"], &evidence)
	}
	return evidence
}

func prototypeKeywordMatchedAny(values []string) bool {
	for _, value := range values {
		if prototypeKeywordMatched(value) {
			return true
		}
	}
	return false
}

func prototypeHintEvidenceMatches(rail miso.Rail, endpoint openCodeEndpoint, sessionId, formId string) bool {
	evidence := openCodeRecentAssistantEvidence(rail, endpoint, sessionId)
	if prototypeKeywordMatchedAny(evidence) {
		return true
	}
	tree, err := fetchAgentChatSessionTree(endpoint, sessionId)
	if err != nil {
		rail.Warnf("Failed to read OpenCode session tree for Agent Chat %s: %v", sessionId, err)
		return false
	}
	forms, err := fetchAgentChatPendingForms(endpoint, tree)
	if err != nil {
		rail.Warnf("Failed to read pending Question Forms for Agent Chat %s: %v", sessionId, err)
		return false
	}
	formEvidence := make([]string, 0)
	for _, form := range forms {
		if formId != "" && form.ID != formId {
			continue
		}
		formEvidence = append(formEvidence, agentChatPendingFormEvidence(form)...)
	}
	return prototypeKeywordMatchedAny(formEvidence)
}

func agentChatHintState(rail miso.Rail, db *gorm.DB, sessionId string) (bool, bool) {
	row, found, err := ticket.FindAgentChatRow(rail, db, sessionId)
	if err != nil {
		rail.Warnf("Failed to read Agent Chat %s for Prototype Hint: %v", sessionId, err)
		return false, false
	}
	return found, row.PrototypeHintSent
}

func markPrototypeHintSent(rail miso.Rail, db *gorm.DB, sessionId string) {
	if err := ticket.MarkAgentChatPrototypeHintSent(rail, db, sessionId); err != nil {
		rail.Warnf("Failed to mark Prototype Hint sent for Agent Chat %s: %v", sessionId, err)
	}
}

func prototypePromptHintLine(rail miso.Rail, db *gorm.DB, endpoint openCodeEndpoint, sessionId, content string) string {
	found, hinted := agentChatHintState(rail, db, sessionId)
	if !found || hinted {
		return ""
	}
	if prototypeHintEvidenceMatches(rail, endpoint, sessionId, "") {
		return prototypeSuggestionLine
	}
	if prototypeKeywordMatched(content) {
		return prototypeHintLine
	}
	return ""
}

func deliverAgentChatPromptWithHint(rail miso.Rail, db *gorm.DB, endpoint openCodeEndpoint, sessionId string, message agentChatMessage) (AgentChatSendResult, error) {
	unlock := ticket.LockAgentChat(sessionId)
	defer unlock()
	line := prototypePromptHintLine(rail, db, endpoint, sessionId, message.content)
	if line != "" {
		message.content += line
	}
	res, err := deliverAgentChatMessage(rail, db, endpoint, sessionId, message)
	if err != nil {
		return res, err
	}
	res.MessageText = message.content
	if line != "" {
		markPrototypeHintSent(rail, db, sessionId)
	}
	return res, nil
}
