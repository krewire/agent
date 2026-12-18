package assistant

import (
	"context"
	"strings"
	"testing"
)

func TestEngine_OfflineBusinessAndCodingModes(t *testing.T) {
	eng := NewFromEnv()

	biz, err := eng.Run(context.Background(), ChatRequest{
		Mode:   "business",
		Prompt: "Summarize unit economics",
	})
	if err != nil {
		t.Fatalf("business run failed: %v", err)
	}
	if biz.Persona != "business-analyst" || !strings.Contains(biz.Reply, "Business Analyst") {
		t.Fatalf("unexpected business response: %+v", biz)
	}

	code, err := eng.Run(context.Background(), ChatRequest{
		Mode:   "coding",
		Prompt: "Refactor router middleware",
	})
	if err != nil {
		t.Fatalf("coding run failed: %v", err)
	}
	if code.Persona != "coding-assistant" || !strings.Contains(code.Reply, "Coding Assistant") {
		t.Fatalf("unexpected coding response: %+v", code)
	}
}
