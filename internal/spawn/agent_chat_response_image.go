package spawn

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/CurtisNewbie/ticketbox/internal/ticket"
	"github.com/curtisnewbie/miso/miso"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type agentChatWorkspace struct {
	endpoint  openCodeEndpoint
	sessionId string
	resolved  bool
	root      string
}

func newAgentChatWorkspace(endpoint openCodeEndpoint, sessionId string) *agentChatWorkspace {
	return &agentChatWorkspace{endpoint: endpoint, sessionId: sessionId}
}

func (w *agentChatWorkspace) resolve() string {
	if w == nil {
		return ""
	}
	if w.resolved {
		return w.root
	}
	w.resolved = true
	session, err := fetchOpenCodeSession(w.endpoint, w.sessionId)
	if err != nil {
		return ""
	}
	dir := strings.TrimSpace(session.Location.Directory)
	if dir == "" || !filepath.IsAbs(dir) {
		return ""
	}
	root, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return ""
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return ""
	}
	w.root = root
	return w.root
}

func openCodeLocalFilePath(raw string) (string, bool) {
	destination := strings.TrimSpace(raw)
	if destination == "" {
		return "", false
	}
	parsed, err := url.Parse(destination)
	if err != nil {
		return "", false
	}
	var path string
	switch strings.ToLower(parsed.Scheme) {
	case "":
		if parsed.Host != "" {
			return "", false
		}
		path = parsed.Path
	case "file":
		if parsed.Host != "" && !strings.EqualFold(parsed.Host, "localhost") {
			return "", false
		}
		if parsed.Opaque != "" {
			path = parsed.Opaque
		} else {
			path = parsed.Path
		}
	default:
		return "", false
	}
	if path == "" || strings.ContainsRune(path, 0) {
		return "", false
	}
	for _, segment := range strings.Split(path, string(filepath.Separator)) {
		if segment == ".." {
			return "", false
		}
	}
	return path, true
}

func openCodeLocalFilePathInWorkspace(root, destination string) (string, bool) {
	if strings.TrimSpace(root) == "" {
		return "", false
	}
	path, ok := openCodeLocalFilePath(destination)
	if !ok {
		return "", false
	}
	candidate := path
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(root, candidate)
	}
	resolved, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", false
	}
	relative, err := filepath.Rel(root, resolved)
	if err != nil {
		return "", false
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) || filepath.IsAbs(relative) {
		return "", false
	}
	return resolved, true
}

func loadOpenCodeResponseImageFile(root, destination string) (openCodeDecodedImage, bool) {
	path, ok := openCodeLocalFilePathInWorkspace(root, destination)
	if !ok {
		return openCodeDecodedImage{}, false
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > ticket.MaxImageSize {
		return openCodeDecodedImage{}, false
	}
	file, err := os.Open(path)
	if err != nil {
		return openCodeDecodedImage{}, false
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, ticket.MaxImageSize+1))
	if err != nil || len(data) > ticket.MaxImageSize {
		return openCodeDecodedImage{}, false
	}
	contentType := http.DetectContentType(data)
	if !ticket.IsAllowedImageType(contentType) {
		return openCodeDecodedImage{}, false
	}
	return openCodeDecodedImage{
		filename:    ticket.SanitizeImageFilename(filepath.Base(path), contentType),
		contentType: contentType,
		data:        data,
	}, true
}

type openCodeMarkdownSpan struct {
	start int
	end   int
}

type openCodeMarkdownLinkSpanParser struct {
	inner parser.InlineParser
	spans map[ast.Node]openCodeMarkdownSpan
}

func (p *openCodeMarkdownLinkSpanParser) Trigger() []byte {
	return p.inner.Trigger()
}

func (p *openCodeMarkdownLinkSpanParser) Parse(parent ast.Node, reader text.Reader, pc parser.Context) ast.Node {
	node := p.inner.Parse(parent, reader, pc)
	if node == nil {
		return nil
	}
	switch node.(type) {
	case *ast.Link, *ast.Image, *ast.AutoLink:
		start := node.Pos()
		if start < 0 {
			return node
		}
		_, position := reader.Position()
		if position.Start > start {
			p.spans[node] = openCodeMarkdownSpan{start: start, end: position.Start}
		}
	}
	return node
}

func parseOpenCodeMarkdown(source []byte) (ast.Node, *openCodeMarkdownLinkSpanParser) {
	spans := map[ast.Node]openCodeMarkdownSpan{}
	spanParser := &openCodeMarkdownLinkSpanParser{
		inner: parser.NewLinkParser(),
		spans: spans,
	}
	autoLinkSpanParser := &openCodeMarkdownLinkSpanParser{
		inner: parser.NewAutoLinkParser(),
		spans: spans,
	}
	md := goldmark.New(goldmark.WithParserOptions(
		parser.WithInlineParsers(
			util.Prioritized(spanParser, 199),
			util.Prioritized(autoLinkSpanParser, 299),
		),
	))
	return md.Parser().Parse(text.NewReader(source)), spanParser
}

func removeOpenCodeMarkdownSpans(source string, spans []openCodeMarkdownSpan) string {
	sort.Slice(spans, func(i, j int) bool {
		return spans[i].start < spans[j].start
	})
	var out strings.Builder
	previous := 0
	for _, span := range spans {
		if span.start < previous || span.end > len(source) || span.end <= span.start {
			continue
		}
		out.WriteString(source[previous:span.start])
		previous = span.end
	}
	out.WriteString(source[previous:])
	return out.String()
}

func openCodeMarkdownLinkDestination(node ast.Node, source string) (string, bool) {
	switch n := node.(type) {
	case *ast.Link:
		return string(n.Destination), true
	case *ast.Image:
		return string(n.Destination), true
	case *ast.AutoLink:
		return string(n.URL([]byte(source))), true
	default:
		return "", false
	}
}

func extractOpenCodeMarkdownResponseImages(source string, workspace *agentChatWorkspace, remaining int) (string, []openCodeDecodedImage) {
	if strings.TrimSpace(source) == "" || remaining <= 0 {
		return source, nil
	}
	doc, spanParser := parseOpenCodeMarkdown([]byte(source))
	if doc == nil {
		return source, nil
	}
	images := make([]openCodeDecodedImage, 0)
	spans := make([]openCodeMarkdownSpan, 0)
	_ = ast.Walk(doc, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		destination, ok := openCodeMarkdownLinkDestination(node, source)
		if !ok {
			return ast.WalkContinue, nil
		}
		if len(images) >= remaining {
			return ast.WalkContinue, nil
		}
		if _, ok := openCodeLocalFilePath(destination); !ok {
			return ast.WalkContinue, nil
		}
		root := workspace.resolve()
		if root == "" {
			return ast.WalkContinue, nil
		}
		image, ok := loadOpenCodeResponseImageFile(root, destination)
		if !ok {
			return ast.WalkContinue, nil
		}
		span, ok := spanParser.spans[node]
		if !ok {
			return ast.WalkContinue, nil
		}
		images = append(images, image)
		spans = append(spans, span)
		return ast.WalkSkipChildren, nil
	})
	if len(images) == 0 {
		return source, nil
	}
	return removeOpenCodeMarkdownSpans(source, spans), images
}

type openCodeAssistantContent struct {
	textParts    []string
	chatParts    []AgentChatPart
	images       []openCodeDecodedImage
	localFiles   []openCodeLocalFile
	settledForms []AgentChatSettledForm
	hasToolPart  bool
}

func openCodeToolResponseImages(rail miso.Rail, state json.RawMessage) []openCodeDecodedImage {
	if len(state) == 0 {
		return nil
	}
	var fields struct {
		Content []json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(state, &fields); err != nil || len(fields.Content) == 0 {
		return nil
	}
	files := make([]json.RawMessage, 0, len(fields.Content))
	for _, raw := range fields.Content {
		var entry struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(raw, &entry); err != nil || entry.Type != openCodeContentPartTypeFile {
			continue
		}
		files = append(files, raw)
	}
	return decodeOpenCodeFileImagesWithLimit(rail, files, ticket.MaxImageSize)
}

func extractOpenCodeAssistantContent(rail miso.Rail, message openCodeMessage, workspace *agentChatWorkspace, options openCodeAssistantContentOptions) openCodeAssistantContent {
	content := openCodeAssistantContent{
		chatParts:    make([]AgentChatPart, 0),
		settledForms: make([]AgentChatSettledForm, 0),
	}
	seenLocalFileHrefs := make(map[string]bool)
	seenToolIDs := make(map[string]bool)
	for _, part := range message.Content {
		if part.Type == openCodeContentPartTypeText && strings.TrimSpace(part.Text) != "" {
			remaining := ticket.MaxTicketImages - len(content.images)
			cleaned, images := extractOpenCodeMarkdownResponseImages(part.Text, workspace, remaining)
			if remaining > 0 && len(images) > 0 {
				content.images = append(content.images, images...)
			}
			if options.includeLocalFiles {
				remainingLocalFiles := maxAgentChatLocalFiles - len(content.localFiles)
				if remainingLocalFiles > 0 {
					files := extractOpenCodeLocalFiles(rail, cleaned, workspace, remainingLocalFiles, seenLocalFileHrefs, options.keepLocalFileData)
					if len(files) > 0 {
						content.localFiles = append(content.localFiles, files...)
					}
				}
			}
			if strings.TrimSpace(cleaned) != "" {
				content.textParts = append(content.textParts, cleaned)
				content.chatParts = append(content.chatParts, AgentChatPart{
					Type: agentChatPartTypeText,
					Text: cleaned,
				})
			}
			continue
		}
		if form, ok := openCodeQuestionSettledForm(message.ID, part); ok {
			content.settledForms = append(content.settledForms, form)
		}
		if toolPart, ok := openCodeToolPart(part); ok {
			if seenToolIDs[toolPart.ID] {
				continue
			}
			seenToolIDs[toolPart.ID] = true
			remaining := ticket.MaxTicketImages - len(content.images)
			if remaining > 0 {
				images := openCodeToolResponseImages(rail, part.State)
				if len(images) > remaining {
					images = images[:remaining]
				}
				content.images = append(content.images, images...)
			}
			content.chatParts = append(content.chatParts, toolPart)
			content.hasToolPart = true
		}
	}
	return content
}
