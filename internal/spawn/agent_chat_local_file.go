package spawn

import (
	"bufio"
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"github.com/yuin/goldmark/ast"
	"gorm.io/gorm"
)

const (
	ErrCodeAgentChatFileNotFound = "AGENT_CHAT_FILE_NOT_FOUND"

	AgentChatLocalFilePath = "/ticket/agent-chats/file"

	maxAgentChatLocalFiles            = 20
	agentChatLocalMarkdownContentType = "text/markdown; charset=utf-8"
	agentChatLocalHTMLContentType     = "text/html; charset=utf-8"
	agentChatLocalMarkdownExtension   = ".md"
	agentChatLocalMarkdownLongExt     = ".markdown"
	agentChatLocalHTMLExtension       = ".html"
	agentChatLocalHTMLShortExt        = ".htm"
)

type AgentChatLocalFile struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	Url         string `json:"url"`
	Href        string `json:"href"`
}

type AgentChatFileParam struct {
	SessionId string
	MessageId string
	Index     string
}

type AgentChatFileDownload struct {
	Filename    string
	ContentType string
	Data        []byte
}

type openCodeAssistantContentOptions struct {
	includeLocalFiles bool
	keepLocalFileData bool
}

type openCodeLocalFile struct {
	filename    string
	contentType string
	href        string
	size        int64
	data        []byte
}

func GetAgentChatFile(rail miso.Rail, db *gorm.DB, p AgentChatFileParam) (AgentChatFileDownload, error) {
	sessionId := strings.TrimSpace(p.SessionId)
	if sessionId == "" {
		return AgentChatFileDownload{}, codedErr(ErrCodeValidationFailed, "Session id is required")
	}
	messageId := strings.TrimSpace(p.MessageId)
	if messageId == "" {
		return AgentChatFileDownload{}, codedErr(ErrCodeValidationFailed, "Message id is required")
	}
	index, err := parseAgentChatNonNegativeIndex(p.Index, "File")
	if err != nil {
		return AgentChatFileDownload{}, err
	}
	observed, err := ticket.ObserveAgentChatSession(rail, db, sessionId)
	if err != nil {
		return AgentChatFileDownload{}, err
	}
	if !observed {
		return AgentChatFileDownload{}, errs.NewErrfCode(ticket.ErrCodeAgentChatNotFound, "Agent Chat %s not found", sessionId)
	}
	endpoint, ok := readOpenCodeEndpoint(rail)
	if !ok {
		return AgentChatFileDownload{}, codedErr(ErrCodeAgentServiceUnavailable, "OpenCode service is unavailable")
	}
	message, err := fetchOpenCodeMessage(endpoint, sessionId, messageId, ErrCodeAgentChatFileNotFound, "Agent Chat File %s not found")
	if err != nil {
		return AgentChatFileDownload{}, err
	}
	if message.Type != openCodeMessageTypeAssistant {
		return AgentChatFileDownload{}, errs.NewErrfCode(ErrCodeAgentChatFileNotFound, "Agent Chat File %s[%d] not found", messageId, index)
	}
	content := extractOpenCodeAssistantContent(rail, message, newAgentChatWorkspace(endpoint, sessionId), openCodeAssistantContentOptions{includeLocalFiles: true, keepLocalFileData: true})
	if index >= len(content.localFiles) || index >= maxAgentChatLocalFiles {
		return AgentChatFileDownload{}, errs.NewErrfCode(ErrCodeAgentChatFileNotFound, "Agent Chat File %s[%d] not found", messageId, index)
	}
	file := content.localFiles[index]
	return AgentChatFileDownload{
		Filename:    file.filename,
		ContentType: file.contentType,
		Data:        file.data,
	}, nil
}

func parseAgentChatNonNegativeIndex(raw, label string) (int, error) {
	value := strings.TrimSpace(raw)
	message := label + " index must be a non-negative integer"
	if value == "" {
		return 0, codedErr(ErrCodeValidationFailed, message)
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return 0, codedErr(ErrCodeValidationFailed, message)
		}
	}
	index, err := strconv.Atoi(value)
	if err != nil {
		return 0, codedErr(ErrCodeValidationFailed, message)
	}
	return index, nil
}

func agentChatLocalFileUrl(sessionId, messageId string, index int) string {
	values := url.Values{}
	values.Set("sessionId", sessionId)
	values.Set("messageId", messageId)
	values.Set("index", strconv.Itoa(index))
	return AgentChatLocalFilePath + "?" + values.Encode()
}

func openCodeLocalFilesMetadata(sessionId, messageId string, files []openCodeLocalFile) []AgentChatLocalFile {
	if len(files) == 0 {
		return nil
	}
	metadata := make([]AgentChatLocalFile, 0, len(files))
	for index, file := range files {
		metadata = append(metadata, AgentChatLocalFile{
			ID:          messageId + ":" + strconv.Itoa(index),
			Filename:    file.filename,
			ContentType: file.contentType,
			Size:        file.size,
			Url:         agentChatLocalFileUrl(sessionId, messageId, index),
			Href:        file.href,
		})
	}
	return metadata
}

func extractOpenCodeLocalFiles(rail miso.Rail, source string, workspace *agentChatWorkspace, remaining int, seen map[string]bool, keepData bool) []openCodeLocalFile {
	if strings.TrimSpace(source) == "" || remaining <= 0 {
		return nil
	}
	root := workspace.resolve()
	if root == "" {
		return nil
	}
	doc, _ := parseOpenCodeMarkdown([]byte(source))
	if doc == nil {
		return nil
	}
	files := make([]openCodeLocalFile, 0)
	if err := ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if _, ok := node.(*ast.Image); ok {
			return ast.WalkSkipChildren, nil
		}
		destination, ok := openCodeMarkdownLinkDestination(node, source)
		if !ok {
			return ast.WalkContinue, nil
		}
		if len(files) >= remaining {
			return ast.WalkContinue, nil
		}
		if seen[destination] {
			return ast.WalkContinue, nil
		}
		file, ok := loadOpenCodeLocalFile(rail, root, destination, keepData)
		if !ok {
			return ast.WalkContinue, nil
		}
		seen[destination] = true
		files = append(files, file)
		return ast.WalkSkipChildren, nil
	}); err != nil {
		rail.Warnf("Failed to walk Agent Chat assistant markdown links: %v", err)
	}
	return files
}

func loadOpenCodeLocalFile(rail miso.Rail, root, destination string, keepData bool) (openCodeLocalFile, bool) {
	path, ok := openCodeLocalFilePathInWorkspace(root, destination)
	if !ok {
		return openCodeLocalFile{}, false
	}
	info, err := os.Stat(path)
	if err != nil {
		if !os.IsNotExist(err) {
			rail.Warnf("Failed to stat Agent Chat Local File %s: %v", destination, err)
		}
		return openCodeLocalFile{}, false
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > ticket.MaxArtifactSize {
		return openCodeLocalFile{}, false
	}
	extension := strings.ToLower(filepath.Ext(path))
	contentType := ""
	fallback := ""
	switch extension {
	case agentChatLocalMarkdownExtension, agentChatLocalMarkdownLongExt:
		contentType = agentChatLocalMarkdownContentType
		fallback = "file.md"
	case agentChatLocalHTMLExtension, agentChatLocalHTMLShortExt:
		contentType = agentChatLocalHTMLContentType
		fallback = "file.html"
	default:
		return openCodeLocalFile{}, false
	}
	file, err := os.Open(path)
	if err != nil {
		rail.Warnf("Failed to open Agent Chat Local File %s: %v", destination, err)
		return openCodeLocalFile{}, false
	}
	defer file.Close()
	openedInfo, err := file.Stat()
	if err != nil {
		rail.Warnf("Failed to stat opened Agent Chat Local File %s: %v", destination, err)
		return openCodeLocalFile{}, false
	}
	if !openedInfo.Mode().IsRegular() || openedInfo.Size() <= 0 || openedInfo.Size() > ticket.MaxArtifactSize {
		return openCodeLocalFile{}, false
	}
	data, size, ok := readOpenCodeLocalFile(rail, file, contentType, keepData)
	if !ok {
		return openCodeLocalFile{}, false
	}
	return openCodeLocalFile{
		filename:    ticket.SanitizeFilename(filepath.Base(path), fallback),
		contentType: contentType,
		href:        destination,
		size:        size,
		data:        data,
	}, true
}

func readOpenCodeLocalFile(rail miso.Rail, file *os.File, contentType string, keepData bool) ([]byte, int64, bool) {
	markdown := contentType == agentChatLocalMarkdownContentType
	if keepData {
		data, err := io.ReadAll(io.LimitReader(file, ticket.MaxArtifactSize+1))
		if err != nil {
			rail.Warnf("Failed to read Agent Chat Local File: %v", err)
			return nil, 0, false
		}
		if len(data) == 0 || len(data) > ticket.MaxArtifactSize {
			return nil, 0, false
		}
		if markdown {
			if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
				return nil, 0, false
			}
		} else if http.DetectContentType(data) != agentChatLocalHTMLContentType {
			return nil, 0, false
		}
		return data, int64(len(data)), true
	}
	if markdown {
		reader := bufio.NewReader(io.LimitReader(file, ticket.MaxArtifactSize+1))
		var total int64
		for {
			r, size, err := reader.ReadRune()
			if err == io.EOF {
				break
			}
			if err != nil {
				rail.Warnf("Failed to read Agent Chat Local File: %v", err)
				return nil, 0, false
			}
			if r == 0 || (r == utf8.RuneError && size == 1) {
				return nil, 0, false
			}
			total += int64(size)
			if total > ticket.MaxArtifactSize {
				return nil, 0, false
			}
		}
		if total == 0 {
			return nil, 0, false
		}
		return nil, total, true
	}
	header := make([]byte, 512)
	n, err := io.ReadFull(file, header)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		rail.Warnf("Failed to read Agent Chat Local File: %v", err)
		return nil, 0, false
	}
	if n == 0 || http.DetectContentType(header[:n]) != agentChatLocalHTMLContentType {
		return nil, 0, false
	}
	rest, err := io.Copy(io.Discard, io.LimitReader(file, ticket.MaxArtifactSize-int64(n)+1))
	total := int64(n) + rest
	if err != nil {
		rail.Warnf("Failed to read Agent Chat Local File: %v", err)
		return nil, 0, false
	}
	if total > ticket.MaxArtifactSize {
		return nil, 0, false
	}
	return nil, total, true
}
