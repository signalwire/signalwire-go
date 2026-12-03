package builtin

import (
	"encoding/base64"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/signalwire/signalwire-go/v3/pkg/skills"
	"github.com/signalwire/signalwire-go/v3/pkg/swaig"
)

// DataSphereServerlessSkill provides DataSphere search using DataMap (serverless execution).
type DataSphereServerlessSkill struct {
	skills.BaseSkill
	spaceName        string
	projectID        string
	token            string
	documentID       string
	count            int
	distance         float64
	toolName         string
	apiURL           string
	authHeader       string
	tags             []any
	language         string
	posToExpand      []any
	maxSynonyms      int
	noResultsMessage string
}

// defaultNoResultsMessage is the default no_results_message, for Setup and
// for the parameter schema. As in Python, {query} stands for the search query.
const defaultNoResultsMessage = "I couldn't find any relevant information for '{query}' in the knowledge base. " +
	"Try rephrasing your question or asking about a different topic."

// NewDataSphereServerless creates a new DataSphereServerlessSkill.
func NewDataSphereServerless(params map[string]any) skills.SkillBase {
	return &DataSphereServerlessSkill{
		BaseSkill: skills.BaseSkill{
			SkillName: "datasphere_serverless",
			SkillDesc: "Search knowledge using DataSphere with serverless DataMap execution",
			SkillVer:  "1.0.0",
			Params:    params,
		},
	}
}

func (s *DataSphereServerlessSkill) RequiredEnvVars() []string {
	if s.Params != nil {
		_, hasSpace := s.Params["space_name"]
		_, hasProject := s.Params["project_id"]
		_, hasToken := s.Params["token"]
		if hasSpace && hasProject && hasToken {
			return nil
		}
	}
	return []string{"SIGNALWIRE_PROJECT_ID", "SIGNALWIRE_API_TOKEN", "SIGNALWIRE_SPACE_NAME"}
}

func (s *DataSphereServerlessSkill) SupportsMultipleInstances() bool { return true }

func (s *DataSphereServerlessSkill) GetInstanceKey() string {
	toolName := s.GetParamString("tool_name", "search_knowledge")
	return "datasphere_serverless_" + toolName
}

func (s *DataSphereServerlessSkill) Setup() bool {
	s.spaceName = s.GetParamString("space_name", os.Getenv("SIGNALWIRE_SPACE_NAME"))
	s.projectID = s.GetParamString("project_id", os.Getenv("SIGNALWIRE_PROJECT_ID"))
	s.token = s.GetParamString("token", os.Getenv("SIGNALWIRE_API_TOKEN"))
	s.documentID = s.GetParamString("document_id", "")

	if s.spaceName == "" || s.projectID == "" || s.token == "" || s.documentID == "" {
		return false
	}

	s.count = s.GetParamInt("count", 1)
	s.distance = s.GetParamFloat("distance", 3.0)
	s.toolName = s.GetParamString("tool_name", "search_knowledge")
	s.apiURL = fmt.Sprintf("https://%s.signalwire.com/api/datasphere/documents/search", s.spaceName)
	s.authHeader = base64.StdEncoding.EncodeToString([]byte(s.projectID + ":" + s.token))

	// Optional NLP parameters
	if v, ok := s.Params["tags"]; ok {
		s.tags, _ = v.([]any)
	}
	s.language = s.GetParamString("language", "")
	if v, ok := s.Params["pos_to_expand"]; ok {
		s.posToExpand, _ = v.([]any)
	}
	s.maxSynonyms = s.GetParamInt("max_synonyms", 0)

	// Configurable no-results message with Python-compatible default. As in
	// Python, {query} stands for the search query.
	s.noResultsMessage = strings.ReplaceAll(s.GetParamString("no_results_message",
		defaultNoResultsMessage,
	), "{query}", "${args.query}")

	return true
}

// RegisterTools returns DataMap-style tool registration for serverless execution.
// The actual tool is registered as a DataMap function that runs on SignalWire servers.
func (s *DataSphereServerlessSkill) RegisterTools() []skills.ToolRegistration {
	// Build webhook params — start with required fields
	webhookParams := map[string]any{
		"document_id":  s.documentID,
		"query_string": "${args.query}",
		"count":        s.count,
		"distance":     s.distance,
	}

	// Conditionally add optional NLP parameters only when provided
	if s.tags != nil {
		webhookParams["tags"] = s.tags
	}
	if s.language != "" {
		webhookParams["language"] = s.language
	}
	if s.posToExpand != nil {
		webhookParams["pos_to_expand"] = s.posToExpand
	}
	if s.maxSynonyms > 0 {
		webhookParams["max_synonyms"] = s.maxSynonyms
	}

	return []skills.ToolRegistration{
		{
			Name:        s.toolName,
			Description: "Search the knowledge base for information (serverless)",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "string",
						"description": "The search query",
					},
				},
				"required": []string{"query"},
			},
			Handler: s.handleSearch,
			SwaigFields: map[string]any{
				"data_map": map[string]any{
					"webhooks": []map[string]any{
						{
							"url":    s.apiURL,
							"method": "POST",
							"headers": map[string]string{
								"Content-Type":  "application/json",
								"Authorization": "Basic " + s.authHeader,
							},
							"params": webhookParams,
							"foreach": map[string]any{
								"input_key":  "chunks",
								"output_key": "formatted_results",
								"max":        s.count,
								"append":     "=== RESULT ===\n${this.text}\n" + strings.Repeat("=", 50) + "\n\n",
							},
							// A webhook's output and expressions expand against the API
							// response, with the call's data under "input", so the query
							// is ${input.args.query} here. The params above and the
							// fallback output below expand against the call's data, where
							// it is ${args.query}.
							//
							// No chunks leaves formatted_results empty: the expression
							// then gives the no-results message instead of the output.
							"expressions": []map[string]any{
								{
									"string":  "${formatted_results}",
									"pattern": `^\s*$`,
									"output": map[string]any{
										"response": toWebhookScope(s.noResultsMessage),
									},
								},
							},
							"output": map[string]any{
								"response": `I found results for "${input.args.query}":` + "\n\n${formatted_results}",
							},
							// The platform reads error_keys on the webhook only. It adds
							// http_code to the response when the status is not 2xx.
							"error_keys": []string{"error", "http_code"},
						},
					},
					"output": map[string]any{
						"response": s.noResultsMessage,
					},
				},
			},
		},
	}
}

// templateRe finds a ${...} or %{...} template: its opening, its helpers (such
// as lc: or enc:, in any case) and its path. The path can hold one nested
// template or function, as in ${meta_data.contacts.${lc:args.department}}.
var templateRe = regexp.MustCompile(`([$%]\{)((?i:[a-z_]+:)*)((?:[^{}]|[$%@]\{[^{}]*\})*)\}`)

// webhookRootRe matches a path that a webhook's output reads at the root:
// global_data and prompt_vars, and input, which holds the call's data. Field
// names match without regard to case.
var webhookRootRe = regexp.MustCompile(`(?i)^(?:global_data|prompt_vars|input)(?:[.\[]|$)`)

// toWebhookScope rewrites a message written for the call's data so that a
// webhook's output or expressions give the same values. There, the call's
// data is under input, so each path gets an input. prefix, except those that
// the webhook scope also has at its root. The helpers are kept.
func toWebhookScope(msg string) string {
	return templateRe.ReplaceAllStringFunc(msg, func(t string) string {
		m := templateRe.FindStringSubmatch(t)
		path := toWebhookScope(m[3])
		if !webhookRootRe.MatchString(path) {
			path = "input." + path
		}
		return m[1] + m[2] + path + "}"
	})
}

// handleSearch is a fallback handler for non-DataMap execution.
func (s *DataSphereServerlessSkill) handleSearch(args map[string]any, _ map[string]any) *swaig.FunctionResult {
	return swaig.NewFunctionResult("This tool is designed for serverless DataMap execution on SignalWire servers.")
}

// GetGlobalData returns global data for agent context.
func (s *DataSphereServerlessSkill) GetGlobalData() map[string]any {
	return map[string]any{
		"datasphere_serverless_enabled": true,
		"document_id":                   s.documentID,
		"knowledge_provider":            "SignalWire DataSphere (Serverless)",
	}
}

func (s *DataSphereServerlessSkill) GetPromptSections() []map[string]any {
	return []map[string]any{
		{
			"title": "Knowledge Search Capability (Serverless)",
			"body":  "You can search a knowledge base using the " + s.toolName + " tool.",
			"bullets": []string{
				"Use " + s.toolName + " for information queries",
				"Search for relevant information using clear, specific queries",
				"Summarize search results in a clear, helpful way",
				"If no results are found, suggest the user try rephrasing their question",
				"This tool executes on SignalWire servers for optimal performance",
			},
		},
	}
}

func (s *DataSphereServerlessSkill) GetParameterSchema() map[string]map[string]any {
	schema := s.BaseSkill.GetParameterSchema()
	schema["space_name"] = map[string]any{"type": "string", "description": "SignalWire space name", "required": true}
	schema["project_id"] = map[string]any{"type": "string", "description": "SignalWire project ID", "required": true, "env_var": "SIGNALWIRE_PROJECT_ID"}
	schema["token"] = map[string]any{"type": "string", "description": "SignalWire API token", "required": true, "hidden": true, "env_var": "SIGNALWIRE_API_TOKEN"}
	schema["document_id"] = map[string]any{"type": "string", "description": "DataSphere document ID", "required": true}
	schema["count"] = map[string]any{"type": "integer", "description": "Number of results", "default": 1, "required": false, "minimum": 1, "maximum": 10}
	schema["distance"] = map[string]any{"type": "number", "description": "Maximum distance threshold for results (lower is more relevant)", "default": 3.0, "required": false, "minimum": 0.0, "maximum": 10.0}
	schema["tags"] = map[string]any{"type": "array", "description": "Tags to filter search results", "required": false, "items": map[string]any{"type": "string"}}
	schema["language"] = map[string]any{"type": "string", "description": "Language code for query expansion (e.g., 'en', 'es')", "required": false}
	schema["pos_to_expand"] = map[string]any{"type": "array", "description": "Parts of speech to expand with synonyms", "required": false, "items": map[string]any{"type": "string", "enum": []string{"NOUN", "VERB", "ADJ", "ADV"}}}
	schema["max_synonyms"] = map[string]any{"type": "integer", "description": "Maximum number of synonyms to use for query expansion", "required": false, "minimum": 1, "maximum": 10}
	schema["no_results_message"] = map[string]any{
		"type":        "string",
		"description": "Message to return when no results are found",
		"default":     defaultNoResultsMessage,
		"required":    false,
	}
	return schema
}

func init() {
	skills.RegisterSkill("datasphere_serverless", NewDataSphereServerless)
}
