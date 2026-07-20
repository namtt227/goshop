package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"goshop/backend/utils"
)

const defaultGeminiModel = "gemini-2.0-flash"

type ChatHandler struct {
	client *http.Client
}

type chatRequest struct {
	Message string `json:"message" binding:"required"`
}

type chatResponse struct {
	Reply  string `json:"reply"`
	Source string `json:"source"`
}

type geminiRequest struct {
	SystemInstruction geminiContent   `json:"systemInstruction"`
	Contents          []geminiContent `json:"contents"`
	GenerationConfig  geminiConfig    `json:"generationConfig"`
}

type geminiConfig struct {
	Temperature     float64 `json:"temperature"`
	MaxOutputTokens int     `json:"maxOutputTokens"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiResponse struct {
	Candidates []struct {
		Content geminiContent `json:"content"`
	} `json:"candidates"`
	Error struct {
		Message string `json:"message"`
	} `json:"error"`
}

func NewChatHandler() *ChatHandler {
	return &ChatHandler{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (h *ChatHandler) Send(c *gin.Context) {
	var req chatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Message is required")
		return
	}

	message := strings.TrimSpace(req.Message)
	if message == "" {
		utils.Fail(c, http.StatusBadRequest, "Message is required")
		return
	}
	if len(message) > 1000 {
		utils.Fail(c, http.StatusBadRequest, "Message must be 1000 characters or fewer")
		return
	}

	if os.Getenv("GEMINI_API_KEY") == "" {
		reply := fixedReply(message)
		utils.OK(c, http.StatusOK, "Fixed response", chatResponse{
			Reply:  reply,
			Source: "fixed",
		})
		return
	}

	reply, err := h.askGemini(c.Request.Context(), message)
	if err != nil {
		reply = fixedReply(message)
		utils.OK(c, http.StatusOK, "Fixed response", chatResponse{
			Reply:  reply,
			Source: "fixed",
		})
		return
	}

	utils.OK(c, http.StatusOK, "Gemini response", chatResponse{
		Reply:  reply,
		Source: "gemini",
	})
}

func (h *ChatHandler) askGemini(ctx context.Context, message string) (string, error) {
	model := strings.TrimSpace(os.Getenv("GEMINI_MODEL"))
	if model == "" {	
		model = defaultGeminiModel
	}

	payload := geminiRequest{
		SystemInstruction: geminiContent{
			Parts: []geminiPart{{
				Text: "You are GoShop Assistant, a concise ecommerce support chatbot. Help users with product discovery, cart, checkout, shipping, returns, and account questions. Do not invent order status or private user data.",
			}},
		},
		Contents: []geminiContent{{
			Role: "user",
			Parts: []geminiPart{{
				Text: message,
			}},
		}},
		GenerationConfig: geminiConfig{
			Temperature:     0.4,
			MaxOutputTokens: 220,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, os.Getenv("GEMINI_API_KEY"))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := h.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var geminiResp geminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil {
		return "", err
	}

	if resp.StatusCode >= http.StatusBadRequest {
		if geminiResp.Error.Message != "" {
			return "", errors.New(geminiResp.Error.Message)
		}
		return "", fmt.Errorf("gemini request failed with status %d", resp.StatusCode)
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("gemini returned an empty response")
	}

	reply := strings.TrimSpace(geminiResp.Candidates[0].Content.Parts[0].Text)
	if reply == "" {
		return "", errors.New("gemini returned an empty reply")
	}

	return reply, nil
}

func fixedReply(message string) string {
	text := strings.ToLower(message)

	switch {
	case strings.Contains(text, "shipping") || strings.Contains(text, "ship") || strings.Contains(text, "delivery") || strings.Contains(text, "giao"):
		return "GoShop usually processes orders quickly after checkout. You can review your order status from the Orders page after signing in."
	case strings.Contains(text, "return") || strings.Contains(text, "refund"):
		return "For returns or refunds, please keep your order number ready and contact GoShop support with the product details."
	case strings.Contains(text, "cart") || strings.Contains(text, "checkout"):
		return "You can add products to your cart, adjust quantities, then continue to checkout when you are ready."
	case strings.Contains(text, "login") || strings.Contains(text, "register") || strings.Contains(text, "account"):
		return "You can sign in or create an account from the top navigation. An account lets you manage your cart and view orders."
	case strings.Contains(text, "product") || strings.Contains(text, "price"):
		return "Tell me what kind of product you are looking for, and I can help you narrow it down by price, category, or use case."
	default:
		return "Hi, I am GoShop Assistant. I can help with products, cart, checkout, shipping, returns, and account questions."
	}
}
