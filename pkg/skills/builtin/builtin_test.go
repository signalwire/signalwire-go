package builtin

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/signalwire/signalwire-go/v3/pkg/skills"
)

// allSkillNames contains the built-in skill names THIS package registers (the
// 17 light skills, zero external deps). The spider skill moved to
// pkg/skills/builtin/spider — it carries goquery/htmlquery/x/net, so isolating
// it means importing this light package never compiles those in. The full
// 18-skill set (light + spider) is asserted by the umbrella package's test in
// pkg/skills/all.
var allSkillNames = []string{
	"datetime",
	"math",
	"joke",
	"weather_api",
	"web_search",
	"wikipedia_search",
	"google_maps",
	"datasphere",
	"datasphere_serverless",
	"swml_transfer",
	"play_background_file",
	"api_ninjas_trivia",
	"native_vector_search",
	"info_gatherer",
	"claude_skills",
	"mcp_gateway",
	"custom_skills",
}

// TestRegistryHasAllSkills verifies the 17 light skills are registered by
// importing this package alone (no spider). The umbrella all package asserts
// the full set including spider.
func TestRegistryHasAllSkills(t *testing.T) {
	registered := skills.ListSkills()
	registeredMap := make(map[string]bool)
	for _, name := range registered {
		registeredMap[name] = true
	}

	for _, name := range allSkillNames {
		if !registeredMap[name] {
			t.Errorf("skill %q not found in registry", name)
		}
	}

	if len(registered) < len(allSkillNames) {
		t.Errorf("expected at least %d registered skills, got %d", len(allSkillNames), len(registered))
	}
}

// TestDateTimeInstantiationAndSetup tests DateTimeSkill.
func TestDateTimeInstantiationAndSetup(t *testing.T) {
	factory := skills.GetSkillFactory("datetime")
	if factory == nil {
		t.Fatal("datetime factory not found")
	}
	s := factory(map[string]any{"timezone": "America/New_York"})
	if s.Name() != "datetime" {
		t.Errorf("expected name 'datetime', got %q", s.Name())
	}
	if !s.Setup() {
		t.Error("datetime Setup() returned false")
	}
	tools := s.RegisterTools()
	if len(tools) == 0 {
		t.Error("datetime RegisterTools() returned empty")
	}
	// datetime registers exactly get_current_time + get_current_date (matches
	// Python; no combined get_datetime tool).
	toolNames := make(map[string]bool)
	for _, tool := range tools {
		toolNames[tool.Name] = true
	}
	for _, want := range []string{"get_current_time", "get_current_date"} {
		if !toolNames[want] {
			t.Errorf("expected tool %q to be registered", want)
		}
	}
	if tools[0].Handler == nil {
		t.Error("datetime tool handler is nil")
	}
}

// TestMathInstantiationAndSetup tests MathSkill.
func TestMathInstantiationAndSetup(t *testing.T) {
	factory := skills.GetSkillFactory("math")
	if factory == nil {
		t.Fatal("math factory not found")
	}
	s := factory(nil)
	if !s.Setup() {
		t.Error("math Setup() returned false")
	}
	tools := s.RegisterTools()
	if len(tools) == 0 {
		t.Error("math RegisterTools() returned empty")
	}
	if tools[0].Name != "calculate" {
		t.Errorf("expected tool name 'calculate', got %q", tools[0].Name)
	}
	// Test the math handler
	result := tools[0].Handler(map[string]any{"expression": "2 + 3"}, nil)
	if result == nil {
		t.Error("math handler returned nil")
	}
}

// TestJokeInstantiationAndSetup tests JokeSkill.
func TestJokeInstantiationAndSetup(t *testing.T) {
	factory := skills.GetSkillFactory("joke")
	if factory == nil {
		t.Fatal("joke factory not found")
	}
	s := factory(nil)
	if !s.Setup() {
		t.Error("joke Setup() returned false")
	}
	tools := s.RegisterTools()
	if len(tools) == 0 {
		t.Error("joke RegisterTools() returned empty")
	}
	// Test handler
	result := tools[0].Handler(nil, nil)
	if result == nil {
		t.Error("joke handler returned nil")
	}
}

// TestWeatherAPISetupWithoutKey tests WeatherAPISkill behavior without key param.
func TestWeatherAPISetupWithoutKey(t *testing.T) {
	factory := skills.GetSkillFactory("weather_api")
	if factory == nil {
		t.Fatal("weather_api factory not found")
	}
	s := factory(nil)
	// Setup succeeds if WEATHER_API_KEY env var is set, otherwise fails
	result := s.Setup()
	if os.Getenv("WEATHER_API_KEY") == "" && result {
		t.Error("weather_api Setup() should return false without api_key and env var")
	}
	if os.Getenv("WEATHER_API_KEY") != "" && !result {
		t.Error("weather_api Setup() should return true when env var is set")
	}
}

// TestWeatherAPISetupWithKey tests WeatherAPISkill succeeds with key.
func TestWeatherAPISetupWithKey(t *testing.T) {
	factory := skills.GetSkillFactory("weather_api")
	s := factory(map[string]any{"api_key": "test-key"})
	if !s.Setup() {
		t.Error("weather_api Setup() returned false with api_key")
	}
	tools := s.RegisterTools()
	if len(tools) == 0 {
		t.Error("weather_api RegisterTools() returned empty")
	}
}

// TestWebSearchSetup tests WebSearchSkill.
func TestWebSearchSetup(t *testing.T) {
	factory := skills.GetSkillFactory("web_search")
	if factory == nil {
		t.Fatal("web_search factory not found")
	}
	// Without params: depends on env vars
	s := factory(nil)
	result := s.Setup()
	hasEnv := os.Getenv("GOOGLE_SEARCH_API_KEY") != "" && os.Getenv("GOOGLE_SEARCH_ENGINE_ID") != ""
	if !hasEnv && result {
		t.Error("web_search Setup() should return false without params and env vars")
	}

	// With params should succeed
	s2 := factory(map[string]any{
		"api_key":          "test-key",
		"search_engine_id": "test-engine",
	})
	if !s2.Setup() {
		t.Error("web_search Setup() returned false with params")
	}
	if !s2.SupportsMultipleInstances() {
		t.Error("web_search should support multiple instances")
	}
}

// TestWikipediaSearchSetup tests WikipediaSearchSkill.
func TestWikipediaSearchSetup(t *testing.T) {
	factory := skills.GetSkillFactory("wikipedia_search")
	if factory == nil {
		t.Fatal("wikipedia_search factory not found")
	}
	s := factory(nil)
	if !s.Setup() {
		t.Error("wikipedia_search Setup() returned false")
	}
	tools := s.RegisterTools()
	if len(tools) == 0 {
		t.Error("wikipedia_search RegisterTools() returned empty")
	}
	if tools[0].Name != "search_wiki" {
		t.Errorf("expected tool name 'search_wiki', got %q", tools[0].Name)
	}
}

// TestGoogleMapsSetup tests GoogleMapsSkill.
func TestGoogleMapsSetup(t *testing.T) {
	factory := skills.GetSkillFactory("google_maps")
	if factory == nil {
		t.Fatal("google_maps factory not found")
	}
	s := factory(nil)
	if s.Setup() {
		t.Error("google_maps Setup() should return false without api_key")
	}

	s2 := factory(map[string]any{"api_key": "test-key"})
	if !s2.Setup() {
		t.Error("google_maps Setup() returned false with api_key")
	}
}

// TestSpiderSetup moved to pkg/skills/builtin/spider (the spider skill now lives
// in its own sub-package so its goquery/htmlquery/x/net deps aren't compiled in
// by importers of the light builtin package).

// TestDataSphereSetup tests DataSphereSkill.
func TestDataSphereSetup(t *testing.T) {
	factory := skills.GetSkillFactory("datasphere")
	if factory == nil {
		t.Fatal("datasphere factory not found")
	}
	s := factory(nil)
	if s.Setup() {
		t.Error("datasphere Setup() should return false without params")
	}

	s2 := factory(map[string]any{
		"space_name":  "test",
		"project_id":  "proj123",
		"token":       "tok123",
		"document_id": "doc123",
	})
	if !s2.Setup() {
		t.Error("datasphere Setup() returned false with all params")
	}
}

// TestDataSphereServerlessSetup tests DataSphereServerlessSkill.
func TestDataSphereServerlessSetup(t *testing.T) {
	factory := skills.GetSkillFactory("datasphere_serverless")
	if factory == nil {
		t.Fatal("datasphere_serverless factory not found")
	}
	s := factory(map[string]any{
		"space_name":  "test",
		"project_id":  "proj123",
		"token":       "tok123",
		"document_id": "doc123",
	})
	if !s.Setup() {
		t.Error("datasphere_serverless Setup() returned false with all params")
	}
	tools := s.RegisterTools()
	if len(tools) == 0 {
		t.Error("datasphere_serverless RegisterTools() returned empty")
	}
}

// TestDataSphereServerlessSchemaDefaultMatchesSetup checks that the schema
// shows the no_results_message default that Setup uses, with {query}.
func TestDataSphereServerlessSchemaDefaultMatchesSetup(t *testing.T) {
	s := NewDataSphereServerless(map[string]any{
		"space_name":  "test",
		"project_id":  "proj123",
		"token":       "tok123",
		"document_id": "doc123",
	}).(*DataSphereServerlessSkill)
	if !s.Setup() {
		t.Fatal("datasphere_serverless Setup() returned false with all params")
	}
	def := as[string](t, s.GetParameterSchema()["no_results_message"]["default"])
	if !strings.Contains(def, "{query}") {
		t.Errorf("schema default %q does not contain {query}", def)
	}
	if got := strings.ReplaceAll(def, "{query}", "${args.query}"); got != s.noResultsMessage {
		t.Errorf("schema default gives %q, Setup's default gives %q", got, s.noResultsMessage)
	}
}

// datasphereServerlessDataMap returns the data_map of the registered
// datasphere_serverless tool.
func datasphereServerlessDataMap(t *testing.T) map[string]any {
	t.Helper()
	s := skills.GetSkillFactory("datasphere_serverless")(map[string]any{
		"space_name":  "test",
		"project_id":  "proj123",
		"token":       "tok123",
		"document_id": "doc123",
	})
	if !s.Setup() {
		t.Fatal("datasphere_serverless Setup() returned false with all params")
	}
	return as[map[string]any](t, s.RegisterTools()[0].SwaigFields["data_map"])
}

// TestDataSphereServerlessWebhookOutputReadsQueryFromInput checks that the
// webhook output names the query through ${input.args.query}. A webhook's
// output expands against the API response, with the call's data under
// "input", so ${args.query} there would expand to nothing.
func TestDataSphereServerlessWebhookOutputReadsQueryFromInput(t *testing.T) {
	dm := datasphereServerlessDataMap(t)
	webhook := as[[]map[string]any](t, dm["webhooks"])[0]
	response := as[map[string]any](t, webhook["output"])["response"]
	want := "I found results for \"${input.args.query}\":\n\n${formatted_results}"
	if response != want {
		t.Errorf("webhook output response = %q, want %q", response, want)
	}
}

// TestDataSphereServerlessParamsAndFallbackReadQueryFromArgs checks that the
// webhook params and the fallback output, which expand against the call's
// data, keep ${args.query}.
func TestDataSphereServerlessParamsAndFallbackReadQueryFromArgs(t *testing.T) {
	dm := datasphereServerlessDataMap(t)
	webhook := as[[]map[string]any](t, dm["webhooks"])[0]
	if got := as[map[string]any](t, webhook["params"])["query_string"]; got != "${args.query}" {
		t.Errorf("webhook params query_string = %q, want %q", got, "${args.query}")
	}
	fallback, _ := dm["output"].(map[string]any)["response"].(string)
	if !strings.Contains(fallback, "${args.query}") {
		t.Errorf("fallback output response = %q, want it to contain %q", fallback, "${args.query}")
	}
}

// TestDataMapSkillsErrorKeysOnWebhook checks that each DataMap skill puts
// error_keys on its webhook, where the platform reads it, and not at the
// data_map level, where the platform ignores it. http_code makes a non-2xx
// response a failure, so the fallback output runs.
func TestDataMapSkillsErrorKeysOnWebhook(t *testing.T) {
	for _, tc := range []struct {
		skill  string
		params map[string]any
	}{
		{"datasphere_serverless", map[string]any{
			"space_name": "test", "project_id": "proj123", "token": "tok123", "document_id": "doc123",
		}},
		{"weather_api", map[string]any{"api_key": "test-key"}},
		{"api_ninjas_trivia", map[string]any{"api_key": "test-key"}},
	} {
		t.Run(tc.skill, func(t *testing.T) {
			s := skills.GetSkillFactory(tc.skill)(tc.params)
			if !s.Setup() {
				t.Fatalf("%s Setup() returned false", tc.skill)
			}
			dm := as[map[string]any](t, s.RegisterTools()[0].SwaigFields["data_map"])
			webhook := as[[]map[string]any](t, dm["webhooks"])[0]
			got, _ := webhook["error_keys"].([]string)
			want := []string{"error", "http_code"}
			if strings.Join(got, ",") != strings.Join(want, ",") {
				t.Errorf("webhook error_keys = %v, want %v", got, want)
			}
			if _, ok := dm["error_keys"]; ok {
				t.Errorf("data_map has error_keys %v; the platform reads them only on a webhook", dm["error_keys"])
			}
		})
	}
}

// TestDataMapSkillsWebhookURLEncodeArguments checks that each DataMap skill
// URL-encodes the argument it puts in its webhook URL. The template scanner
// does not see these URLs, because the skills build them from parts.
func TestDataMapSkillsWebhookURLEncodeArguments(t *testing.T) {
	t.Setenv("WEATHER_API_BASE_URL", "")
	t.Setenv("API_NINJAS_BASE_URL", "")
	for _, tc := range []struct {
		skill string
		want  string
	}{
		{"weather_api", "https://api.weatherapi.com/v1/current.json?key=test-key&q=${lc:enc:args.location}&aqi=no"},
		{"api_ninjas_trivia", "https://api.api-ninjas.com/v1/trivia?category=%{enc:args.category}"},
	} {
		t.Run(tc.skill, func(t *testing.T) {
			s := skills.GetSkillFactory(tc.skill)(map[string]any{"api_key": "test-key"})
			if !s.Setup() {
				t.Fatalf("%s Setup() returned false", tc.skill)
			}
			dm := as[map[string]any](t, s.RegisterTools()[0].SwaigFields["data_map"])
			webhook := as[[]map[string]any](t, dm["webhooks"])[0]
			if got := as[string](t, webhook["url"]); got != tc.want {
				t.Errorf("webhook url = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestDataSphereServerlessNoResultsExpression checks that a search with no
// chunks gives the no-results message. The expression reads the empty
// formatted_results. Its output reads the call's data from the webhook scope,
// and the fallback output reads it from the call's data, so both give the
// same message.
func TestDataSphereServerlessNoResultsExpression(t *testing.T) {
	for _, tc := range []struct {
		name         string
		params       map[string]any
		wantWebhook  string
		wantFallback string
	}{
		{
			name: "default message",
			wantWebhook: "I couldn't find any relevant information for '${input.args.query}' in the knowledge base. " +
				"Try rephrasing your question or asking about a different topic.",
			wantFallback: "I couldn't find any relevant information for '${args.query}' in the knowledge base. " +
				"Try rephrasing your question or asking about a different topic.",
		},
		{
			name:         "query placeholder",
			params:       map[string]any{"no_results_message": "Nothing on '{query}'"},
			wantWebhook:  "Nothing on '${input.args.query}'",
			wantFallback: "Nothing on '${args.query}'",
		},
		{
			name:         "helpers",
			params:       map[string]any{"no_results_message": "${lc:args.query} ${enc:args.query} ${fmt_ph:caller_id_num}"},
			wantWebhook:  "${lc:input.args.query} ${enc:input.args.query} ${fmt_ph:input.caller_id_num}",
			wantFallback: "${lc:args.query} ${enc:args.query} ${fmt_ph:caller_id_num}",
		},
		{
			name:         "percent form",
			params:       map[string]any{"no_results_message": "Nothing on %{args.query}"},
			wantWebhook:  "Nothing on %{input.args.query}",
			wantFallback: "Nothing on %{args.query}",
		},
		{
			name:         "call details and metadata",
			params:       map[string]any{"no_results_message": "${caller_id_name}: ${meta_data.x} ${args.items[0]}"},
			wantWebhook:  "${input.caller_id_name}: ${input.meta_data.x} ${input.args.items[0]}",
			wantFallback: "${caller_id_name}: ${meta_data.x} ${args.items[0]}",
		},
		{
			name:         "webhook root kept",
			params:       map[string]any{"no_results_message": "${global_data.topic} ${prompt_vars.time_of_day} ${input.args.query}"},
			wantWebhook:  "${global_data.topic} ${prompt_vars.time_of_day} ${input.args.query}",
			wantFallback: "${global_data.topic} ${prompt_vars.time_of_day} ${input.args.query}",
		},
		{
			name:         "nested template",
			params:       map[string]any{"no_results_message": "Call ${meta_data.contacts.${lc:args.department}}"},
			wantWebhook:  "Call ${input.meta_data.contacts.${lc:input.args.department}}",
			wantFallback: "Call ${meta_data.contacts.${lc:args.department}}",
		},
		{
			name:         "functions untouched",
			params:       map[string]any{"no_results_message": "@{strftime_tz America/Chicago %Y} ${args.query}"},
			wantWebhook:  "@{strftime_tz America/Chicago %Y} ${input.args.query}",
			wantFallback: "@{strftime_tz America/Chicago %Y} ${args.query}",
		},
		{
			name:         "template inside a function",
			params:       map[string]any{"no_results_message": "Code @{separate ${args.code}}"},
			wantWebhook:  "Code @{separate ${input.args.code}}",
			wantFallback: "Code @{separate ${args.code}}",
		},
		{
			name:         "function nested in a path",
			params:       map[string]any{"no_results_message": "Call ${meta_data.contacts.@{echo sales}}"},
			wantWebhook:  "Call ${input.meta_data.contacts.@{echo sales}}",
			wantFallback: "Call ${meta_data.contacts.@{echo sales}}",
		},
		{
			name:         "helpers in any case",
			params:       map[string]any{"no_results_message": "${LC:args.query} ${Enc:Lc:args.query}"},
			wantWebhook:  "${LC:input.args.query} ${Enc:Lc:input.args.query}",
			wantFallback: "${LC:args.query} ${Enc:Lc:args.query}",
		},
		{
			name:         "paths in any case",
			params:       map[string]any{"no_results_message": "${ARGS.query} ${INPUT.args.query} ${Global_Data.topic} ${PROMPT_VARS.time_of_day}"},
			wantWebhook:  "${input.ARGS.query} ${INPUT.args.query} ${Global_Data.topic} ${PROMPT_VARS.time_of_day}",
			wantFallback: "${ARGS.query} ${INPUT.args.query} ${Global_Data.topic} ${PROMPT_VARS.time_of_day}",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			params := map[string]any{
				"space_name":  "test",
				"project_id":  "proj123",
				"token":       "tok123",
				"document_id": "doc123",
			}
			for k, v := range tc.params {
				params[k] = v
			}
			s := skills.GetSkillFactory("datasphere_serverless")(params)
			if !s.Setup() {
				t.Fatal("datasphere_serverless Setup() returned false with all params")
			}
			dm := as[map[string]any](t, s.RegisterTools()[0].SwaigFields["data_map"])
			webhook := as[[]map[string]any](t, dm["webhooks"])[0]

			exprs, _ := webhook["expressions"].([]map[string]any)
			if len(exprs) != 1 {
				t.Fatalf("webhook expressions = %v, want one", webhook["expressions"])
			}
			expr := exprs[0]
			if expr["string"] != "${formatted_results}" {
				t.Errorf("expression string = %q, want %q", expr["string"], "${formatted_results}")
			}
			re := regexp.MustCompile(as[string](t, expr["pattern"]))
			if !re.MatchString("") {
				t.Errorf("expression pattern %q does not match empty results", expr["pattern"])
			}
			if re.MatchString("=== RESULT ===\nsome text\n") {
				t.Errorf("expression pattern %q matches non-empty results", expr["pattern"])
			}
			if got := as[map[string]any](t, expr["output"])["response"]; got != tc.wantWebhook {
				t.Errorf("expression output response = %q, want %q", got, tc.wantWebhook)
			}
			if got := as[map[string]any](t, dm["output"])["response"]; got != tc.wantFallback {
				t.Errorf("fallback output response = %q, want %q", got, tc.wantFallback)
			}
		})
	}
}

// TestSWMLTransferSetup tests SWMLTransferSkill.
func TestSWMLTransferSetup(t *testing.T) {
	factory := skills.GetSkillFactory("swml_transfer")
	if factory == nil {
		t.Fatal("swml_transfer factory not found")
	}
	s := factory(nil)
	if s.Setup() {
		t.Error("swml_transfer Setup() should return false without transfers")
	}

	s2 := factory(map[string]any{
		"transfers": map[string]any{
			"sales": map[string]any{
				"url":     "https://example.com/sales",
				"message": "Transferring to sales...",
			},
		},
	})
	if !s2.Setup() {
		t.Error("swml_transfer Setup() returned false with transfers")
	}
	if !s2.SupportsMultipleInstances() {
		t.Error("swml_transfer should support multiple instances")
	}
}

// TestPlayBackgroundFileSetup tests PlayBackgroundFileSkill.
func TestPlayBackgroundFileSetup(t *testing.T) {
	factory := skills.GetSkillFactory("play_background_file")
	if factory == nil {
		t.Fatal("play_background_file factory not found")
	}
	s := factory(nil)
	if s.Setup() {
		t.Error("play_background_file Setup() should return false without files")
	}

	s2 := factory(map[string]any{
		"files": []any{
			map[string]any{
				"key":         "test",
				"description": "Test file",
				"url":         "https://example.com/test.mp3",
			},
		},
	})
	if !s2.Setup() {
		t.Error("play_background_file Setup() returned false with files")
	}
	if !s2.SupportsMultipleInstances() {
		t.Error("play_background_file should support multiple instances")
	}
}

// TestAPINinjasTriviaSetup tests APINinjasTriviaSkill.
func TestAPINinjasTriviaSetup(t *testing.T) {
	factory := skills.GetSkillFactory("api_ninjas_trivia")
	if factory == nil {
		t.Fatal("api_ninjas_trivia factory not found")
	}
	s := factory(nil)
	result := s.Setup()
	if os.Getenv("API_NINJAS_KEY") == "" && result {
		t.Error("api_ninjas_trivia Setup() should return false without api_key and env var")
	}

	s2 := factory(map[string]any{"api_key": "test-key"})
	if !s2.Setup() {
		t.Error("api_ninjas_trivia Setup() returned false with api_key")
	}
}

// TestNativeVectorSearchSetup tests NativeVectorSearchSkill.
func TestNativeVectorSearchSetup(t *testing.T) {
	factory := skills.GetSkillFactory("native_vector_search")
	if factory == nil {
		t.Fatal("native_vector_search factory not found")
	}
	// Without remote_url should fail
	s := factory(nil)
	if s.Setup() {
		t.Error("native_vector_search Setup() should return false without remote_url")
	}
}

// TestInfoGathererSetup tests InfoGathererSkill.
func TestInfoGathererSetup(t *testing.T) {
	factory := skills.GetSkillFactory("info_gatherer")
	if factory == nil {
		t.Fatal("info_gatherer factory not found")
	}
	s := factory(nil)
	if s.Setup() {
		t.Error("info_gatherer Setup() should return false without questions")
	}

	s2 := factory(map[string]any{
		"questions": []any{
			map[string]any{
				"key_name":      "name",
				"question_text": "What is your name?",
			},
			map[string]any{
				"key_name":      "age",
				"question_text": "How old are you?",
			},
		},
	})
	if !s2.Setup() {
		t.Error("info_gatherer Setup() returned false with questions")
	}
	tools := s2.RegisterTools()
	if len(tools) != 2 {
		t.Errorf("expected 2 tools from info_gatherer, got %d", len(tools))
	}
	if !s2.SupportsMultipleInstances() {
		t.Error("info_gatherer should support multiple instances")
	}
}

// TestClaudeSkillsSetup tests ClaudeSkillsSkill.
func TestClaudeSkillsSetup(t *testing.T) {
	factory := skills.GetSkillFactory("claude_skills")
	if factory == nil {
		t.Fatal("claude_skills factory not found")
	}

	// Without skills_path: Setup() must return false.
	s := factory(nil)
	if s.Setup() {
		t.Error("claude_skills Setup() should return false without skills_path")
	}

	// With a non-existent path: Setup() must return false.
	s2 := factory(map[string]any{"skills_path": "/nonexistent/path/that/does/not/exist"})
	if s2.Setup() {
		t.Error("claude_skills Setup() should return false with non-existent skills_path")
	}

	// With a valid directory (using os.TempDir): Setup() returns true (0 skills is valid).
	tmpDir := t.TempDir()
	s3 := factory(map[string]any{"skills_path": tmpDir})
	if !s3.Setup() {
		t.Error("claude_skills Setup() returned false with valid (empty) skills_path")
	}
}

// TestMCPGatewaySetup tests MCPGatewaySkill.
func TestMCPGatewaySetup(t *testing.T) {
	factory := skills.GetSkillFactory("mcp_gateway")
	if factory == nil {
		t.Fatal("mcp_gateway factory not found")
	}
	s := factory(nil)
	if s.Setup() {
		t.Error("mcp_gateway Setup() should return false without gateway_url")
	}
}

// TestCustomSkillsSetup tests CustomSkillsSkill.
func TestCustomSkillsSetup(t *testing.T) {
	factory := skills.GetSkillFactory("custom_skills")
	if factory == nil {
		t.Fatal("custom_skills factory not found")
	}
	s := factory(nil)
	if s.Setup() {
		t.Error("custom_skills Setup() should return false without tools")
	}

	s2 := factory(map[string]any{
		"tools": []any{
			map[string]any{
				"name":        "greet",
				"description": "Greet the user",
				"response":    "Hello!",
			},
		},
	})
	if !s2.Setup() {
		t.Error("custom_skills Setup() returned false with tools")
	}
	tools := s2.RegisterTools()
	if len(tools) == 0 {
		t.Error("custom_skills RegisterTools() returned empty")
	}
	if tools[0].Name != "greet" {
		t.Errorf("expected tool name 'greet', got %q", tools[0].Name)
	}
}

// TestSkillManagerLoadUnload tests SkillManager operations.
func TestSkillManagerLoadUnload(t *testing.T) {
	sm := skills.NewSkillManager()

	// Load a simple skill
	factory := skills.GetSkillFactory("joke")
	if factory == nil {
		t.Fatal("joke factory not found")
	}
	s := factory(nil)

	ok, errMsg := sm.LoadSkill(s)
	if !ok {
		t.Fatalf("LoadSkill failed: %s", errMsg)
	}

	// Verify loaded
	if !sm.HasSkill("joke") {
		t.Error("HasSkill returned false after loading")
	}

	loaded := sm.ListLoadedSkills()
	if len(loaded) != 1 {
		t.Errorf("expected 1 loaded skill, got %d", len(loaded))
	}

	// Get skill
	got := sm.GetSkill("joke")
	if got == nil {
		t.Error("GetSkill returned nil")
	}

	// Try loading again (should fail)
	ok, _ = sm.LoadSkill(s)
	if ok {
		t.Error("LoadSkill should fail for already loaded skill")
	}

	// Unload
	if !sm.UnloadSkill("joke") {
		t.Error("UnloadSkill returned false")
	}
	if sm.HasSkill("joke") {
		t.Error("HasSkill returned true after unloading")
	}

	// Unload non-existent
	if sm.UnloadSkill("nonexistent") {
		t.Error("UnloadSkill should return false for non-existent skill")
	}
}

// TestSkillManagerLoadWithEnvVarRequirement tests env var validation.
func TestSkillManagerLoadWithEnvVarRequirement(t *testing.T) {
	sm := skills.NewSkillManager()

	// weather_api without API key env var should fail.
	// If the env var is currently set, temporarily unset it.
	origKey := os.Getenv("WEATHER_API_KEY")
	_ = os.Unsetenv("WEATHER_API_KEY")
	defer func() {
		if origKey != "" {
			_ = os.Setenv("WEATHER_API_KEY", origKey)
		}
	}()

	factory := skills.GetSkillFactory("weather_api")
	s := factory(nil)
	ok, errMsg := sm.LoadSkill(s)
	if ok {
		t.Error("LoadSkill should fail without required env vars")
	}
	if errMsg == "" {
		t.Error("expected error message for missing env vars")
	}
}

// TestBaseSkillDefaults tests BaseSkill default method implementations.
func TestBaseSkillDefaults(t *testing.T) {
	b := &skills.BaseSkill{
		SkillName: "test",
		SkillDesc: "Test skill",
	}

	if b.Name() != "test" {
		t.Errorf("expected name 'test', got %q", b.Name())
	}
	if b.Description() != "Test skill" {
		t.Errorf("expected description 'Test skill', got %q", b.Description())
	}
	if b.Version() != "1.0.0" {
		t.Errorf("expected version '1.0.0', got %q", b.Version())
	}
	if b.RequiredEnvVars() != nil {
		t.Error("expected nil RequiredEnvVars")
	}
	if b.SupportsMultipleInstances() {
		t.Error("expected SupportsMultipleInstances to be false")
	}
	if b.GetHints() != nil {
		t.Error("expected nil GetHints")
	}
	if b.GetGlobalData() != nil {
		t.Error("expected nil GetGlobalData")
	}
	if b.GetPromptSections() != nil {
		t.Error("expected nil GetPromptSections")
	}
	if b.GetInstanceKey() != "test" {
		t.Errorf("expected instance key 'test', got %q", b.GetInstanceKey())
	}

	schema := b.GetParameterSchema()
	if schema == nil {
		t.Error("expected non-nil GetParameterSchema")
	}
	if _, ok := schema["swaig_fields"]; !ok {
		t.Error("expected swaig_fields in parameter schema")
	}
	if _, ok := schema["skip_prompt"]; !ok {
		t.Error("expected skip_prompt in parameter schema")
	}

	// Cleanup should not panic
	b.Cleanup()
}

// TestBaseSkillParamHelpers tests parameter extraction helpers.
func TestBaseSkillParamHelpers(t *testing.T) {
	b := &skills.BaseSkill{
		SkillName: "test",
		SkillDesc: "Test",
		Params: map[string]any{
			"name":    "alice",
			"count":   42,
			"rate":    3.14,
			"enabled": true,
		},
	}

	if b.GetParamString("name", "default") != "alice" {
		t.Error("GetParamString failed")
	}
	if b.GetParamString("missing", "default") != "default" {
		t.Error("GetParamString default failed")
	}
	if b.GetParamInt("count", 0) != 42 {
		t.Error("GetParamInt failed")
	}
	if b.GetParamInt("missing", 99) != 99 {
		t.Error("GetParamInt default failed")
	}
	if b.GetParamFloat("rate", 0) != 3.14 {
		t.Error("GetParamFloat failed")
	}
	if b.GetParamBool("enabled", false) != true {
		t.Error("GetParamBool failed")
	}
	if b.GetParamBool("missing", false) != false {
		t.Error("GetParamBool default failed")
	}

	// Nil params
	b2 := &skills.BaseSkill{SkillName: "test2", SkillDesc: "Test2"}
	if b2.GetParamString("x", "def") != "def" {
		t.Error("GetParamString with nil params failed")
	}
}

// TestMathHandler tests the math calculation handler.
func TestMathHandler(t *testing.T) {
	factory := skills.GetSkillFactory("math")
	s := factory(nil)
	s.Setup()
	tools := s.RegisterTools()
	handler := tools[0].Handler

	tests := []struct {
		expr   string
		expect bool // whether result should contain "="
	}{
		{"2 + 3", true},
		{"10 / 2", true},
		{"(4 + 6) * 2", true},
		{"", false}, // empty expression
	}

	for _, tc := range tests {
		result := handler(map[string]any{"expression": tc.expr}, nil)
		if result == nil {
			t.Errorf("handler returned nil for expr %q", tc.expr)
			continue
		}
		resultMap := result.ToMap()
		response, _ := resultMap["response"].(string)
		if tc.expect && response == "" {
			t.Errorf("expected non-empty response for expr %q", tc.expr)
		}
	}
}

// TestDateTimeHandler tests the datetime handler.
func TestDateTimeHandler(t *testing.T) {
	factory := skills.GetSkillFactory("datetime")
	s := factory(nil)
	s.Setup()
	tools := s.RegisterTools()
	handler := tools[0].Handler

	result := handler(map[string]any{"timezone": "UTC"}, nil)
	if result == nil {
		t.Error("datetime handler returned nil")
	}

	// Test invalid timezone
	result2 := handler(map[string]any{"timezone": "Invalid/Zone"}, nil)
	if result2 == nil {
		t.Error("datetime handler returned nil for invalid timezone")
	}
}

// TestAllSkillsHaveFactories verifies every registered skill has a working factory.
func TestAllSkillsHaveFactories(t *testing.T) {
	for _, name := range allSkillNames {
		factory := skills.GetSkillFactory(name)
		if factory == nil {
			t.Errorf("no factory registered for skill %q", name)
			continue
		}

		// Each factory should produce a valid SkillBase
		s := factory(nil)
		if s == nil {
			t.Errorf("factory for %q returned nil", name)
			continue
		}
		if s.Name() != name {
			t.Errorf("skill %q has Name() = %q", name, s.Name())
		}
		if s.Description() == "" {
			t.Errorf("skill %q has empty Description()", name)
		}
		if s.Version() == "" {
			t.Errorf("skill %q has empty Version()", name)
		}
	}
}

// TestSkillsWithNoEnvVarsCanSetup tests that skills without env var requirements
// can successfully call Setup().
func TestSkillsWithNoEnvVarsCanSetup(t *testing.T) {
	// Skills that should Setup() successfully without any env vars or params
	simpleSkills := map[string]map[string]any{
		"datetime":         nil,
		"math":             nil,
		"joke":             nil,
		"wikipedia_search": nil,
	}

	for name, params := range simpleSkills {
		factory := skills.GetSkillFactory(name)
		if factory == nil {
			t.Errorf("factory not found for %q", name)
			continue
		}
		s := factory(params)
		if !s.Setup() {
			t.Errorf("skill %q Setup() returned false (expected true)", name)
		}
		tools := s.RegisterTools()
		if len(tools) == 0 {
			t.Errorf("skill %q RegisterTools() returned empty", name)
		}
		for _, tool := range tools {
			if tool.Handler == nil {
				t.Errorf("skill %q tool %q has nil handler", name, tool.Name)
			}
		}
	}
}
