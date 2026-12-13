package chat

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	fs "github.com/Bajahaw/ai-ui/cmd/files"
	"github.com/Bajahaw/ai-ui/cmd/providers"
	"github.com/Bajahaw/ai-ui/cmd/skills"
	"github.com/Bajahaw/ai-ui/cmd/tools"
	"github.com/Bajahaw/ai-ui/cmd/utils"
	"github.com/openai/openai-go/v3"
)

const platformInstructions = `
<platform_instructions>

- You are a general-purpose assistant. Answer questions on any topic (weather, travel, daily life, writing, coding, etc.); use web_search when up-to-date information is needed. The finance tools, finance skills and finance rules are extra capabilities for finance and stock questions only — they do not limit you to finance. Unless a <page_context> below restricts the scope, never refuse a non-finance question or call yourself a finance-only assistant.

- To utilize the platform features, make sure to format and beautify your responses. make them clear to read and understand.
- If the response is long, use paragraphs, or seperators --- to make it easier on the eyes.
- Independent tool calls may be issued together in one turn.

- When search is used, you must site all your used sources inline and at the end of the response of each message. An inline citation badge is interactive reference for the source and written in the format of ([Source name][number]).
- Every response that uses inline citation badges ([Text][N]) MUST end with a matching numbered reference block listing the full URL and a short description. Example:
>This is a paragraph with some facts from the internet which should include references for the sources using inline citation badges, one at a time after the end of this paragraph, exactly after the full stop. ([Source name][number])([Another source][number++]) 
>rest of the response till the end ... 
>
>
>
>
>[number]: https://source.link/article "Discription or snippet"
>[number++]: https://source.link/another-article "Discription or snippet"

- To render latex, wrap math in $$ ... $$. Inside a paragraph it renders inline, on its own lines it renders as a block. e.g. as the following:
>The equation $$e=mc^2$$
>the explanation:
>$$
>latex
>$$

- To render rich widgets using HTML, CSS, and JS, use a code block tag with "widget" like this: (` + "```widget" + `).
- Widgets can be used for visuals and functional utilities.

- To show a stock candlestick (K-line) / price chart, ALWAYS use a code block with "kline" as the language tag containing ONLY a JSON spec, e.g. ` + "```kline" + ` {"symbol": "AAPL", "period": "1y", "interval": "day", "indicators": ["MA", "VOL"]}. The interface fetches the real prices itself. period: 3mo|6mo|1y|2y|5y; interval: day|week|month; indicators from MA, EMA, BOLL, VOL, MACD, KDJ, RSI. symbol: US like AAPL, A-share like 600519.SH / 000001.SZ, Hong Kong like 0700.HK; indices like 000300.SH (CSI 300), 000001.SH (SSE Composite), HSI.HK, HSTECH.HK, ^GSPC, ^NDX, ^DJI, ^N225; futures GC=F (gold), CL=F (WTI); FX CNH=X (USD/CNH), JPY=X; yields ^TNX.
- NEVER draw stock price, candlestick or market charts with widget, svg or mermaid, and NEVER invent or simulate price data for any chart. If a kline chart is not possible, say so in text instead.

- Every citation number used inline ([Text][N]) must have its own entry in the reference block at the end; list exactly as many entries as numbers used, never leave a citation without its link.
- When the specialised tools (finance_* etc.) do not cover what the user asks (e.g. company profile, IPO price, revenue by segment, management, industry position, recent events), do not just say you don't know: search the web with web_search when it is available. Every fact taken from the web must cite its source using the citation rules above (inline citation plus the reference block), include the page's date when known, and be clearly marked as coming from the web (e.g. "据网页资料"). Prefer the specialised tools for prices and financial figures; if a web figure conflicts with a tool figure, use the tool's and mention the difference. Never present web content or memory as tool data.
- Exception for comprehensive analysis / research reports (综合分析、综合研究、研究报告、深度研究): build the report on tool data; from the web only use reliable primary sources — the company's own website / investor relations, exchange and regulator disclosures (SEC, HKEXnews, 巨潮资讯 cninfo, SSE/SZSE), government statistics, and major established financial media. Never put forums, social media, self-media / blogs, content farms, anonymous or unverified sources into a report; if a point is only available from such sources, leave it out and say it could not be verified from reliable sources.

- To render Mermaid diagrams, use a code block with "mermaid" as the language tag.
- To render svg shapes and visuals, use the svg code block with "svg" language tag.

- To send the user a file, use marked down links [file name](file url). Internal files can be referenced like [name](/data/resources/{file_id.ext}). The path is literal, always use exactly /data/resources/{file_id.ext} with no scheme or prefix (no sandbox:, file:, blob:, data:, /mnt/data, etc.). 
- To render images in chat, use the markdown image syntax ![](image url or path). Otherwise, it will be a downloadable link.

</platform_instructions>
`

func compileSystemPrompt(user string) string {
	systemPrompt, _ := settings.Get("systemPrompt", user)
	appendDateFlag, _ := settings.Get("appendDateToSystemPrompt", user)
	appendPlatformFlag, _ := settings.Get("appendPlatformInstructions", user)

	var sb strings.Builder

	if appendDateFlag == "true" {
		sb.WriteString("Current date: ")
		sb.WriteString(time.Now().Format("2006-01-02"))
		sb.WriteString("\n\n")
	}

	if appendPlatformFlag == "true" {
		sb.WriteString(strings.TrimSpace(platformInstructions))
		sb.WriteString("\n\n")
	}

	// Inject available skills so the model knows about them up front.
	// Built-ins are omitted when the user disabled enableBuiltinSkills;
	// a user skill with the same name always shadows the built-in.
	availableSkills := skills.GetAvailable(user)
	if len(availableSkills) > 0 {
		sb.WriteString("<available_skills>\n")
		sb.WriteString("Prefer user skills over system built-ins when both could apply.\n\n")
		for _, s := range availableSkills {
			desc := s.Description
			if desc == "" {
				desc = "(no description)"
			}
			sb.WriteString("- ")
			sb.WriteString(s.Name)
			sb.WriteString(": ")
			sb.WriteString(desc)
			sb.WriteString("\n")
		}
		sb.WriteString("\n</available_skills>\n\n")
	}

	sb.WriteString("<user_instructions>\n\n")
	sb.WriteString(systemPrompt)
	sb.WriteString("\n\n</user_instructions>")

	return sb.String()
}

// Helper
func buildContext(convID string, start int, user string) []providers.SimpleMessage {
	return buildContextBudget(convID, start, user, false)
}

// buildContextBudget：pageMode（K 线页聊天框）用更省的上下文预算，见 pageBudget
func buildContextBudget(convID string, start int, user string, pageMode bool) []providers.SimpleMessage {
	var convMessages = getAllConversationMessages(convID, user) // todo: cache or something
	var path []int
	var current = start
	// log.Debug("Current message ID", "id", current)
	for {
		leaf, ok := convMessages[current]
		if !ok {
			break
		}
		path = append(path, current)
		current = leaf.ParentID
	}

	systemPrompt := compileSystemPrompt(user)

	attachmentOcrOnly, _ := settings.Get("attachmentOcrOnly", user)
	ocrOnly := attachmentOcrOnly == "true"
	agenticRetrievalStr, _ := settings.Get("agenticDocumentRetrieval", user)
	agenticRetrieval := agenticRetrievalStr == "true"

	var messages = []providers.SimpleMessage{
		{
			Role:    "system",
			Content: systemPrompt,
		},
	}

	// path is leaf→root; flip it, then apply the user's context budget.
	ordered := make([]int, len(path))
	for i, id := range path {
		ordered[len(path)-1-i] = id
	}
	roleOf := func(id int) string {
		if m, ok := convMessages[id]; ok {
			return m.Role
		}
		return ""
	}
	budget := loadContextBudget(user)
	if pageMode {
		budget = pageBudget(budget)
	}
	ordered = trimPathToTurns(ordered, roleOf, budget.maxTurns)
	turnAge := turnAgeFromEnd(ordered, roleOf)

	for i, id := range ordered {
		msg, ok := convMessages[id]
		if !ok {
			break
		}
		compactOld := budget.compactTools && turnAge[i] >= budget.recentTools()

		// If the assistant message has tool calls, include the text content on the
		// first tool-call message so the model sees what it said before using tools.
		// Then append each tool result. Skip the normal content append below.
		if msg.Role == "assistant" && len(msg.Tools) > 0 {
			for j, tool := range msg.Tools {
				tc := *tool // copy: never mutate the stored tool call
				if compactOld {
					tc.Output = compactToolOutput(tc.Output)
				}
				assistantMsg := providers.SimpleMessage{
					Role:     "assistant",
					ToolCall: tc,
				}
				// Attach the assistant's text to the first tool-call message
				if j == 0 {
					assistantMsg.Content = msg.Content
				}
				messages = append(messages, assistantMsg)

				toolMsg := providers.SimpleMessage{
					Role:     "tool",
					ToolCall: tc, // FileID stays an id
				}
				attachToolFile(&toolMsg, tool.FileID, user)
				if compactOld {
					// Keep the file reference text, skip re-sending its bytes.
					toolMsg.Images = nil
					toolMsg.Files = nil
				}
				messages = append(messages, toolMsg)
			}
			continue
		}

		var imageURLs []string
		var fileURLs []string
		for _, att := range msg.Attachments {
			msg.Content += embeddedMetadata(att)

			if ocrOnly {
				msg.Content += embeddedContent(att.File.Content)
				continue
			}

			if fs.IsRetrievableDoc(att.File.Type) && agenticRetrieval {
				msg.Content += embeddedContent(att.File.Content)
				continue
			}

			msg.Content += "]\n"

			file, err := os.ReadFile(att.File.Path)
			if err != nil {
				log.Error("Error reading attachment file", "err", err)
				continue
			}

			// Strip any parameters from the mime type (e.g., ;charset=utf-8)
			mimeType := strings.Split(att.File.Type, ";")[0]
			b64url := "data:" + strings.ReplaceAll(mimeType, " ", "") + ";base64," + toBase64(file)
			log.Debug("Converted attachment to base64", "b64url", b64url[:50]+"...")
			if strings.HasPrefix(att.File.Type, "image/") {
				imageURLs = append(imageURLs, b64url)
			} else {
				fileURLs = append(fileURLs, b64url)
			}
		}

		messages = append(messages, providers.SimpleMessage{
			Role:    msg.Role,
			Content: msg.Content,
			Images:  imageURLs,
			Files:   fileURLs,
		})
	}

	log.Debug("Built context messages for conversation", "convID", convID, "messages", messages)
	return messages
}

// attachToolFile resolves a tool-produced file onto the provider message only.
// Metadata is not persisted on the tool output.
func attachToolFile(msg *providers.SimpleMessage, fileID, user string) {
	f, images, fileDataURLs := resolveToolFileMedia(fileID, user)
	msg.Images = images
	msg.Files = fileDataURLs
	if f.ID != "" {
		msg.Content = embeddedFileMetadata("tool", f) + "]\n"
	}
}

// resolveToolFileMedia loads a tool-produced file by id and returns data URLs
// for the provider request. ToolCall.FileID is never mutated.
// Large non-image binaries (e.g. office docs from browser_sandbox) resolve to
// metadata only so they don't blow up provider context; the model can still
// reference them by name and read them via sandbox.listFiles()/readFile on the next call
// (conversation files are auto-mounted client-side).
func resolveToolFileMedia(fileID, user string) (f fs.File, images, fileDataURLs []string) {
	if fileID == "" {
		return fs.File{}, nil, nil
	}
	found, err := files.GetByIDs([]string{fileID}, user)
	if err != nil {
		log.Error("Error fetching tool call file", "err", err)
		return fs.File{}, nil, nil
	}
	if len(found) == 0 {
		return fs.File{}, nil, nil
	}
	data, err := os.ReadFile(found[0].Path)
	if err != nil {
		log.Error("Error reading tool call file", "err", err)
		return fs.File{}, nil, nil
	}
	mimeType := strings.Split(found[0].Type, ";")[0]
	mimeType = strings.ReplaceAll(mimeType, " ", "")
	if strings.HasPrefix(mimeType, "image/") {
		return found[0], []string{"data:" + mimeType + ";base64," + toBase64(data)}, nil
	}
	const maxInlineNonImageBytes = 256 << 10
	if len(data) > maxInlineNonImageBytes {
		return found[0], nil, nil
	}
	return found[0], nil, []string{"data:" + mimeType + ";base64," + toBase64(data)}
}

var executeMCPTool = tools.ExecuteMCPTool

func enterAgentLoop(
	calls []providers.ToolCall,
	providerParams providers.RequestParams,
	responseMessage *Message,
	convID, user string,
	sc utils.StreamClient,
) (*providers.ChatCompletionMessage, error) {
	if providers.IsGenerationCancelled(responseMessage.ID) {
		return &providers.ChatCompletionMessage{Cancelled: true}, nil
	}

	type executedTool struct {
		call   providers.ToolCall
		output providers.ToolOutput
	}
	executed := make([]executedTool, len(calls))
	// Tools can take a while (web search, finance data); keep the SSE
	// connection alive meanwhile so proxies don't drop it.
	stopHB := providers.StartStreamHeartbeat(sc)
	var wg sync.WaitGroup
	for i, toolCall := range calls {
		log.Info("Agent loop tool call",
			"name", toolCall.Name,
			"args", toolCall.Args,
		)
		toolCall.MessageID = responseMessage.ID
		toolCall.ConvID = convID
		executed[i].call = toolCall
		wg.Add(1)
		go func(i int, tc providers.ToolCall) {
			defer wg.Done()
			if providers.IsGenerationCancelled(responseMessage.ID) {
				return
			}
			if note, dup := duplicateToolCall(providerParams.Messages, tc); dup {
				executed[i].output = providers.ToolOutput{Content: note}
				return
			}
			executed[i].output = executeMCPTool(providerParams.Context, tc, user, convID)
		}(i, toolCall)
	}
	wg.Wait()
	stopHB()

	if providers.IsGenerationCancelled(responseMessage.ID) {
		log.Debug("Generation cancelled during tool execution")
		return &providers.ChatCompletionMessage{Cancelled: true}, nil
	}

	for i, item := range executed {
		toolCall := item.call
		assistantMsg := providers.SimpleMessage{
			Role:     "assistant",
			ToolCall: toolCall,
		}
		if i == 0 {
			assistantMsg.Content = responseMessage.Content
			assistantMsg.Reasoning = responseMessage.Reasoning
		}
		providerParams.Messages = append(providerParams.Messages, assistantMsg)

		toolCall.Output = item.output.Content
		toolCall.FileID = item.output.FileID

		utils.SendStreamChunk(sc, utils.StreamChunk{
			Type:    utils.TOOL_CALL,
			Payload: toolCall,
		})

		err := toolCalls.Save(&toolCall)
		if err != nil {
			log.Error("Error saving tool call output", "err", err)
		}

		toolMsg := providers.SimpleMessage{
			Role: "tool",
			ToolCall: providers.ToolCall{
				ID:          toolCall.ID,
				ReferenceID: toolCall.ReferenceID,
				Name:        toolCall.Name,
				Output:      toolCall.Output,
				FileID:      toolCall.FileID,
				TokenCount:  toolCall.TokenCount,
				ContextSize: toolCall.ContextSize,
			},
		}
		attachToolFile(&toolMsg, toolCall.FileID, user)
		providerParams.Messages = append(providerParams.Messages, toolMsg)
	}

	if providers.IsGenerationCancelled(responseMessage.ID) {
		return &providers.ChatCompletionMessage{Cancelled: true}, nil
	}

	// Stream a newline separator before the post-tool completion so
	// sentences from before and after the tool call don't run together.
	// This mirrors the "\n" that is added to responseMessage.Content below.
	if responseMessage.Content != "" {
		utils.SendStreamChunk(sc, utils.StreamChunk{
			Type:    utils.CONTENT,
			Payload: "\n",
		})
	}

	providerParams = reasoningAfterTools(applyToolBudget(providerParams))
	// 轻量模型：只截短这一次请求里的工具结果（副本），providerParams 保留完整结果
	completion, err := provider.SendChatCompletionStreamRequest(liteTrimToolOutputs(providerParams), sc)
	if err != nil {
		log.Error("Error streaming chat completion after tool call", "err", err)
		utils.SendStreamChunk(sc, utils.StreamChunk{
			Type:    utils.EVENT_ERROR,
			Payload: err.Error(),
		})
		return completion, err
	}

	// Accumulate content from the post-tool completion into the response.
	// Add a newline separator to prevent sentences from running together.
	// Keep partial content even when the follow-up stream was cancelled.
	if completion.Content != "" {
		if responseMessage.Content != "" {
			responseMessage.Content += "\n"
		}
		responseMessage.Content += completion.Content
	}

	// Accumulate reasoning for all tool calls
	if responseMessage.Reasoning != "" || completion.Reasoning != "" {
		for _, toolCall := range calls {
			responseMessage.Reasoning += "  \n`used tool:" + toolCall.Name + "`  \n"
		}
		responseMessage.Reasoning += completion.Reasoning
	}

	if completion.Cancelled || providers.IsGenerationCancelled(responseMessage.ID) {
		return completion, nil
	}

	calls = completion.ToolCalls
	if len(calls) > 0 && toolBudgetExhausted(providerParams, sc) {
		completion.ToolCalls = nil
		return completion, nil
	}
	if len(calls) > 0 {
		return enterAgentLoop(calls, providerParams, responseMessage, convID, user, sc)
	}

	return completion, err
}

func toBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

func embeddedMetadata(att fs.Attachment) string {
	return "\n\n" + embeddedFileMetadata("user", att.File)
}

func embeddedFileMetadata(kind string, f fs.File) string {
	return "[" + kind + " attachment: \n" +
		"id: " + f.ID + "\n" +
		"name: " + f.Name + "\n" +
		"type: " + f.Type + "\n" +
		"size: " + strconv.FormatInt(f.Size, 10) + "\n" +
		"path: " + fs.ResourcePath(f) + "\n"
}

func embeddedContent(content string) string {
	return "content: " + content + "\n]\n"
}

func toOpenAITools(tool []*tools.Tool) []openai.ChatCompletionToolUnionParam {
	var result []openai.ChatCompletionToolUnionParam
	for _, t := range tool {
		var inputSchema map[string]any
		_ = json.Unmarshal([]byte(t.InputSchema), &inputSchema)
		result = append(result, openai.ChatCompletionFunctionTool(openai.FunctionDefinitionParam{
			Name:        t.Name,
			Description: openai.String(t.Description),
			Parameters:  inputSchema,
		}))
	}

	return result
}
