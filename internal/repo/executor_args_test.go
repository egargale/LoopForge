package repo

import "testing"

// Non-OpenAI gateways reject Codex's builtin web_search tool, which fails every
// turn of a SOP node ("responses_feature_not_supported"). MCP is the only tool
// allowlist for runs, so the builtin must stay disabled.
func TestBuiltInCodexExecutorDisablesWebSearch(t *testing.T) {
	executor, ok := BuiltInExecutor("codex")
	if !ok {
		t.Fatal("codex executor is not registered")
	}
	for i := 0; i < len(executor.Args)-1; i++ {
		if executor.Args[i] == "-c" && executor.Args[i+1] == `web_search="disabled"` {
			return
		}
	}
	t.Fatalf("codex args must disable web_search, got %v", executor.Args)
}
