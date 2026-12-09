package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/glennprays/mcp-whatsapp-gateway/internal/config"
	"github.com/glennprays/mcp-whatsapp-gateway/internal/gateway"
	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// HTTPServer wraps the HTTP MCP server instance
type HTTPServer struct {
	server  *mcp.Server
	port    string
	handler http.Handler
}

// NewHTTPServer creates a new MCP server with HTTP+SSE transport
func NewHTTPServer(cfg *config.Config, gatewayClient gateway.GatewayClient) (*HTTPServer, error) {
	// Create MCP server instance
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "whatsapp-gateway",
		Version: "0.7.0",
	}, nil)

	// Register all tools (same as stdio)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "send_text_message",
		Description: "Send a text message to a WhatsApp contact or group",
	}, createSendTextMessageHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "send_image_message",
		Description: "Send an image message to a WhatsApp contact or group",
	}, createSendImageMessageHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "send_audio_message",
		Description: "Send an audio message to a WhatsApp contact or group",
	}, createSendAudioMessageHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "send_video_message",
		Description: "Send a video message to a WhatsApp contact or group",
	}, createSendVideoMessageHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "send_document_message",
		Description: "Send a document message to a WhatsApp contact or group",
	}, createSendDocumentMessageHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "edit_message",
		Description: "Edit a previously sent message",
	}, createEditMessageHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_message",
		Description: "Delete a previously sent message",
	}, createDeleteMessageHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "react_to_message",
		Description: "React to a message with an emoji",
	}, createReactToMessageHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "send_location_message",
		Description: "Send a location with GPS coordinates to a WhatsApp number or group",
	}, createSendLocationMessageHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "send_poll_message",
		Description: "Send a poll with question and options to a WhatsApp number or group",
	}, createSendPollMessageHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "send_sticker_message",
		Description: "Send a sticker from a URL to a WhatsApp number or group",
	}, createSendStickerMessageHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_job_status",
		Description: "Poll the status of a queued message job by its job_id (returned by send_* tools when the gateway runs in queue mode). Returns status (queued/processing/completed/failed), the message_id once completed, and any error.",
	}, createGetJobStatusHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_latest_incoming_messages",
		Description: "Fetch the most recent incoming WhatsApp messages. Useful for reading OTPs, verification codes, or recent conversation context. Returns newest first (text, image, video, audio, document, sticker, location, poll). Optional limit (default 10, max 50).",
	}, createGetLatestIncomingMessagesHandler(gatewayClient))

	// Contact & group read tools (same as stdio)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_contacts",
		Description: "List the account's locally-synced WhatsApp contacts (paginated via limit/offset). Reads the local address book; an empty result is normal, never an error.",
	}, createListContactsHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_contact_info",
		Description: "Look up one contact's WhatsApp profile by chat (a number, user JID, or @lid): status text, current picture id, verified business name, linked-device count, and lid.",
	}, createGetContactInfoHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_avatar",
		Description: "Get a chat's profile picture URL (user or @g.us group). Set preview for the low-res thumbnail. Returns available=false with reason 'not_set' (no picture) or 'hidden' (privacy) instead of failing.",
	}, createGetAvatarHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_groups",
		Description: "List the account's joined WhatsApp groups as lightweight summaries (no participant roster; use get_group_info for one group's full detail).",
	}, createListGroupsHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_group_info",
		Description: "Get one group's full detail plus its participant roster by chat (a @g.us group JID). The account must be a member (403 if not, 404 if absent).",
	}, createGetGroupInfoHandler(gatewayClient))

	// Two-way conversation tools (same as stdio)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "mark_read",
		Description: "Mark one or more messages in a chat as read (blue ticks). Provide chat (canonical recipient) and message_ids[]; sender (the message author's JID/number) is required for group chats. This is a conversation-affecting action governed by the gateway's outbound pacer (per-account pace + per-recipient cap); over-budget calls are paced or rejected with 429.",
	}, createMarkReadHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "send_typing",
		Description: "Set the typing indicator in a chat: state = composing (typing…), recording (recording audio…), or paused (cleared). This is a conversation-affecting action governed by the gateway's outbound pacer (per-account pace + per-recipient cap); over-budget calls are paced or rejected with 429.",
	}, createSendTypingHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "check_connection_status",
		Description: "Check if the WhatsApp session is active and authenticated",
	}, createCheckConnectionStatusHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "check_contact",
		Description: "Check whether a phone number is registered on WhatsApp",
	}, createCheckContactHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "check_health",
		Description: "Check if the WhatsApp Gateway service is reachable",
	}, createCheckHealthHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_webhook",
		Description: "Get the current webhook configuration",
	}, createGetWebhookHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "register_webhook",
		Description: "Register a webhook URL to receive WhatsApp events. Optional events[] limits delivery to the listed event types; message.from_me (messages the owner sends from the phone) is delivered only when listed.",
	}, createRegisterWebhookHandler(gatewayClient))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_webhook",
		Description: "Delete the currently registered webhook",
	}, createDeleteWebhookHandler(gatewayClient))

	// Create SSE handler
	handler := mcp.NewSSEHandler(func(r *http.Request) *mcp.Server {
		// Apply Basic auth middleware in production
		if cfg.IsProduction() && cfg.IsHTTPTransport() {
			if !checkBasicAuth(r, cfg.BasicAuthUser, cfg.BasicAuthPassword) {
				return nil // Return nil to trigger 400 Bad Request
			}
		}
		return server
	}, nil)

	return &HTTPServer{
		server:  server,
		port:    cfg.GetPort(),
		handler: handler,
	}, nil
}

// RunHTTP starts the server with HTTP+SSE transport
func (s *HTTPServer) RunHTTP(ctx context.Context) error {
	// Configure HTTP server
	addr := fmt.Sprintf(":%s", s.port)
	httpServer := &http.Server{
		Addr:    addr,
		Handler: s.handler,
	}

	// Start HTTP server; surface startup failures (e.g. port in use)
	// instead of only printing them inside the goroutine
	errCh := make(chan error, 1)
	go func() {
		fmt.Printf("HTTP+SSE server listening on %s\n", addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	// Wait for context cancellation or server failure
	select {
	case err := <-errCh:
		return fmt.Errorf("HTTP server error: %w", err)
	case <-ctx.Done():
	}

	// Graceful shutdown, bounded so a hung connection cannot block exit
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("HTTP server shutdown: %w", err)
	}

	return nil
}

// checkBasicAuth verifies Basic authentication credentials
func checkBasicAuth(r *http.Request, username, password string) bool {
	user, pass, ok := r.BasicAuth()
	if !ok {
		return false
	}
	return user == username && pass == password
}

// Close shuts down the server
func (s *HTTPServer) Close() error {
	// The MCP SDK handles cleanup automatically
	return nil
}
