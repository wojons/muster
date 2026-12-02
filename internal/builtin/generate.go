package builtin

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"net/url"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/wojons/muster/pkg/cmdstore"
	"github.com/wojons/muster/pkg/config"
	"github.com/wojons/muster/pkg/generator"
	"github.com/wojons/muster/pkg/openapi"
)

func newGenerateCommand(cfg *config.Config) *cobra.Command {
	var baseURL string
	var listStore bool
	var clearStore bool

	cmd := &cobra.Command{
		Use:   "generate [<spec-path-or-url>]",
		Short: "Generate commands from OpenAPI specification",
		Long: `Generate CLI commands dynamically from an OpenAPI 3.0 or 3.1 specification.

The generator parses the spec and creates Cobra commands for each API operation.
Accepts either a local file path or a remote URL (http/https).

Commands are persisted to storage and loaded on subsequent CLI invocations.

Use --list to inspect the current persisted store, or --clear to remove it.`,
		Args: func(cmd *cobra.Command, args []string) error {
			// --list and --clear don't require a spec argument
			if listStore || clearStore {
				return cobra.NoArgs(cmd, args)
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			// DF-060: resolve the active profile the same way every other
			// profile-aware command does (flag > MUSTER_PROFILE > persisted
			// default_profile) and namespace the command store by it.
			var activeProfile string
			{
				p, perr := ensureStoreProfileName(config.ResolveProfile(cmd, cfg).Name)
				if perr != nil {
					return perr
				}
				activeProfile = p
			}

			// --list: show current persisted store info
			if listStore {
				return listPersistedStore(cfg, activeProfile)
			}

			// --clear: remove the persisted store
			if clearStore {
				return clearPersistedStore(cfg, activeProfile)
			}

			specPath := args[0]
			fmt.Printf("Loading spec from: %s\n", specPath)

			// Determine whether to load from file or URL
			var data []byte
			var err error
			var specSourceURL string
			if strings.HasPrefix(specPath, "http://") || strings.HasPrefix(specPath, "https://") {
				data, err = fetchSpec(specPath, specHeaders)
				if err != nil {
					return fmt.Errorf("fetch spec from URL: %w", err)
				}
				// DF-015: remember the fetch URL so relative server URLs in
				// the spec can be resolved against it below.
				specSourceURL = specPath
			} else {
				data, err = os.ReadFile(specPath)
				if err != nil {
					return fmt.Errorf("read spec file: %w", err)
				}
			}

			ctx := context.Background()
			opts := openapi.DefaultParseOptions()

			parser := openapi.NewParser()
			result, err := parser.Parse(ctx, data, opts)
			if err != nil {
				return fmt.Errorf("parse spec: %w", err)
			}

			// DF-015: resolve RELATIVE server URLs (e.g. "/api/v3") against
			// the spec fetch URL so generated commands carry a usable
			// absolute base URL. No-op for local-file specs (specSourceURL
			// empty — relative servers keep the historical behavior, and the
			// run handler fails with an actionable hint if executed).
			openapi.ApplySourceURLToDocument(result.Document, specSourceURL)

			fmt.Printf("✓ Parsed spec (version: %s)\n", result.Version)
			// PROTO-006: state the conversion explicitly — a Swagger 2.0
			// document was transparently upgraded to the OpenAPI 3.x model
			// before parsing.
			if result.ConvertedFromSwagger2 {
				fmt.Println("✓ Converted from Swagger/OpenAPI 2.0 to OpenAPI 3.x")
			}

			// Resolve the base URL for this run. An EXPLICIT --base-url wins
			// over the spec's servers[0] for EVERY generated command — the
			// flag promises an override, so silently discarding it when the
			// spec ships a servers[] entry is not acceptable. Without the
			// flag the spec's absolute servers[0] keeps its historical
			// precedence (DF-007).
			baseURLExplicit := cmd.Flags().Changed("base-url") && baseURL != ""
			resolution := resolveGenerateBaseURL(baseURL, baseURLExplicit, result.Document)
			baseURLPath := resolution.URL
			fmt.Println(resolution.Describe())
			// REVIEW-MUSTER-15: disclose when the spec's declared server
			// origin differs from the fetch origin, so a resolved-but-unexpected
			// base URL (e.g. http://localhost:9803 bound while fetching port 19103)
			// is visible instead of silently persisted.
			if specSourceURL != "" && result.Document != nil && len(result.Document.Servers) > 0 && result.Document.Servers[0] != nil {
				specServer := result.Document.Servers[0].URL
				if strings.Contains(specServer, "://") {
					if su, err := url.Parse(specServer); err == nil {
						if fu, ferr := url.Parse(specSourceURL); ferr == nil {
							if su.Host != "" && fu.Host != "" && !strings.EqualFold(su.Host, fu.Host) {
								fmt.Printf("Warning: spec declares server URL %s but was fetched from %s; persisted base URL is %s (per spec servers[0])\n",
									specServer, specSourceURL, baseURLPath)
							}
						}
					}
				}
			}
			// PROTO-006: the generator must never return an empty command
			// set for a document that parsed successfully. The one measured
			// way a 2.0 document could produce zero commands was a missing
			// paths section (openapi2conv drops the field when absent);
			// refuse that loudly instead of persisting an empty store.
			ops, err := parser.ExtractOperations(result.Document)
			if err != nil {
				return fmt.Errorf("extract operations: %w", err)
			}
			if len(ops) == 0 {
				return fmt.Errorf("spec %q declares no operations (no paths section); nothing to generate", specPath)
			}

			genCfg := generator.Config{
				AppName:          "openapi-cli",
				BaseURL:          baseURLPath,
				BaseURLOverride:  baseURLExplicit,
				DefaultFormat:    "table",
				SupportedFormats: []string{"table", "json", "yaml"},
			}

			gen, err := generator.NewGenerator(genCfg)
			if err != nil {
				return fmt.Errorf("create generator: %w", err)
			}

			commands, err := gen.GenerateCommands(result.Document)
			if err != nil {
				return fmt.Errorf("generate commands: %w", err)
			}

			fmt.Printf("✓ Generated %d command groups\n", len(commands))

			// Convert commands to metadata and persist
			metadata, err := commandsToMetadata(commands, specPath, baseURLPath, result.Document, data, baseURLExplicit)
			if err != nil {
				return fmt.Errorf("convert commands to metadata: %w", err)
			}

			// Warn if overwriting a store with a different spec_hash
			if err := warnOnOverwrite(metadata, cfg, activeProfile); err != nil {
				return err
			}

			if err := persistCommands(metadata, cfg, activeProfile); err != nil {
				return fmt.Errorf("persist commands: %w", err)
			}
			fmt.Printf("✓ Commands persisted to storage\n")

			// Register commands to parent for immediate use
			if cmd.Parent() != nil {
				for _, generatedCmd := range commands {
					cmd.Parent().AddCommand(generatedCmd)
				}
				fmt.Print(generateRegistrationSummary(commands))
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&baseURL, "base-url", "u", "", "Base URL for the API (e.g., https://api.example.com); overrides servers[0] declared by the spec")
	cmd.Flags().BoolVar(&listStore, "list", false, "List the current persisted command store")
	cmd.Flags().BoolVar(&clearStore, "clear", false, "Remove the persisted command store")
	cmd.Flags().StringArrayVar(&specHeaders, "header", nil, "Header for the spec request (format: 'Name: Value', repeatable) — for authenticated spec URLs")

	return cmd
}

// defaultBaseURLFromSpec returns the spec's first server URL when it is an
// absolute URL, otherwise the legacy placeholder. Relative server URLs
// (e.g. "/api" or "") cannot be used as an HTTP request base URL; when the
// spec was fetched over http(s) they are resolved upstream
// (openapi.ApplySourceURLToDocument, DF-015) before this runs, and anything
// still relative fails at execution with the actionable --base-url /
// MUSTER_BASE_URL hint instead of the bare "unsupported protocol scheme".
func defaultBaseURLFromSpec(doc *openapi3.T) string {
	if doc != nil && len(doc.Servers) > 0 && doc.Servers[0] != nil {
		if u := doc.Servers[0].URL; strings.Contains(u, "://") {
			return u
		}
	}
	return "https://api.example.com"
}

// generateBaseURLResolution is the outcome of resolving the base URL for a
// `generate` run: the URL itself, where it came from, and — when an explicit
// --base-url displaced a server the spec declared — what was overridden.
type generateBaseURLResolution struct {
	URL string
	// Source is a short human-readable description of where URL came from
	// (used when nothing was overridden).
	Source string
	// Overrode is the spec's root servers[0] URL that an explicit
	// --base-url displaced, empty when nothing was displaced.
	Overrode string
}

// Describe renders the resolution as the single observability line printed
// at generate time, so the precedence is visible instead of implicit.
func (r generateBaseURLResolution) Describe() string {
	if r.Overrode != "" {
		return fmt.Sprintf("Base URL: %s (from --base-url; overrides spec servers[0]: %s)", r.URL, r.Overrode)
	}
	return fmt.Sprintf("Base URL: %s (%s)", r.URL, r.Source)
}

// resolveGenerateBaseURL applies the precedence contract of generate's
// --base-url flag:
//
//   - explicit --base-url wins over the spec's root servers[0] (and, via
//     generator.Config.BaseURLOverride, over every operation/path-level
//     server too) — it is the URL the user asked for;
//   - otherwise the spec's absolute servers[0] is used, unchanged (DF-007);
//   - a spec with no usable server falls back to the historical placeholder.
//
// A RELATIVE servers[0] is not a usable base URL (DF-015), so it never wins
// over the placeholder regardless of the flag.
func resolveGenerateBaseURL(flagURL string, flagSet bool, doc *openapi3.T) generateBaseURLResolution {
	specServer := ""
	if doc != nil && len(doc.Servers) > 0 && doc.Servers[0] != nil {
		specServer = doc.Servers[0].URL
	}
	specServerUsable := strings.Contains(specServer, "://")

	if flagSet && flagURL != "" {
		res := generateBaseURLResolution{URL: flagURL, Source: "from --base-url"}
		if specServerUsable {
			res.Overrode = specServer
		}
		return res
	}

	switch {
	case specServerUsable:
		return generateBaseURLResolution{URL: specServer, Source: "from spec servers[0]"}
	case specServer != "":
		return generateBaseURLResolution{
			URL:    defaultBaseURLFromSpec(doc),
			Source: "spec servers[0] is relative, using default",
		}
	default:
		return generateBaseURLResolution{
			URL:    defaultBaseURLFromSpec(doc),
			Source: "spec declares no servers, using default",
		}
	}
}

// commandsToMetadata converts generated cobra.Commands to persistent metadata.
// baseURLOverride carries the caller's explicit --base-url intent: when set,
// every persisted command records that URL instead of the spec's per-operation
// servers[0], so a reloaded store targets what the user asked for.
func commandsToMetadata(commands []*cobra.Command, specPath, baseURL string, doc *openapi3.T, specData []byte, baseURLOverride bool) (*cmdstore.StoredData, error) {
	var commandMetadatas []cmdstore.CommandMetadata

	// Extract operations from the spec
	for _, cmd := range commands {
		// Recursively process subcommands
		extractCommandMetadata(cmd, specPath, baseURL, doc, &commandMetadatas, baseURLOverride)
	}

	// Calculate spec hash from the already-loaded spec data
	specHash := computeSpecHash(specData)

	metadata := &cmdstore.StoredData{
		SpecPath: specPath,
		SpecHash: specHash,
		BaseURL:  baseURL,
		Commands: commandMetadatas,
	}

	return metadata, nil
}

// extractOperationFromCommandAndSpec finds the OpenAPI operation that corresponds to a command
func extractOperationFromCommandAndSpec(cmd *cobra.Command, doc *openapi3.T) (path, method string, args []string) {
	// Try to match command name to operation ID or infer from naming convention
	commandName := cmd.Name()

	// Search all operations in the spec
	for p, pathItem := range doc.Paths.Map() {
		methods := map[string]*openapi3.Operation{
			"GET":     pathItem.Get,
			"POST":    pathItem.Post,
			"PUT":     pathItem.Put,
			"PATCH":   pathItem.Patch,
			"DELETE":  pathItem.Delete,
			"HEAD":    pathItem.Head,
			"OPTIONS": pathItem.Options,
		}

		for m, operation := range methods {
			if operation == nil {
				continue
			}

			// Try exact operation ID match
			if operation.OperationID == commandName {
				// Extract path parameters
				args = extractPathParamsFromPath(p)
				return p, m, args
			}

			// Try kebab-case match (e.g., "list-pets" → "listPets")
			opID := toKebabCase(operation.OperationID)
			if opID == commandName {
				args = extractPathParamsFromPath(p)
				return p, m, args
			}
		}
	}

	// If no match found, try to infer from command name patterns
	// e.g., "list-pets" → GET /pets, "create-pet" → POST /pets
	if inferPath, inferMethod := inferFromCommandName(commandName); inferPath != "" {
		args = extractPathParamsFromPath(inferPath)
		return inferPath, inferMethod, args
	}

	// Default: can't determine
	return "", "", nil
}

// getOperationServerURL extracts the server URL for a specific operation from the spec.
// Resolution order: per-operation servers → path-level servers → root-level servers.
func getOperationServerURL(doc *openapi3.T, path, method string) string {
	if doc == nil || path == "" || method == "" {
		return ""
	}
	pathItem := doc.Paths.Find(path)
	if pathItem == nil {
		return ""
	}
	operation := pathItem.GetOperation(method)
	if operation == nil {
		return ""
	}
	if operation.Servers != nil && len(*operation.Servers) > 0 && (*operation.Servers)[0] != nil {
		return (*operation.Servers)[0].URL
	}
	if len(pathItem.Servers) > 0 && pathItem.Servers[0] != nil {
		return pathItem.Servers[0].URL
	}
	if len(doc.Servers) > 0 && doc.Servers[0] != nil {
		return doc.Servers[0].URL
	}
	return ""
}

// extractPathParamsFromPath extracts parameter names from a path template
func extractPathParamsFromPath(path string) []string {
	params := make([]string, 0)
	parts := strings.Split(path, "/")
	for _, part := range parts {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			params = append(params, part[1:len(part)-1])
		}
	}
	return params
}

// inferFromCommandName tries to infer path and method from command name
func inferFromCommandName(name string) (path, method string) {
	// Common patterns: list-pets, create-pet, get-pet, update-pet, delete-pet
	parts := strings.Split(name, "-")
	if len(parts) < 2 {
		return "", ""
	}

	action := parts[0]
	resource := parts[len(parts)-1]

	// Convert resource to plural if needed
	resourcePlural := pluralize(resource)

	switch action {
	case "list":
		return "/" + resourcePlural, "GET"
	case "get":
		return "/" + resourcePlural + "/{" + singularize(resource) + "Id}", "GET"
	case "create":
		return "/" + resourcePlural, "POST"
	case "update":
		return "/" + resourcePlural + "/{" + singularize(resource) + "Id}", "PUT"
	case "delete":
		return "/" + resourcePlural + "/{" + singularize(resource) + "Id}", "DELETE"
	}

	return "", ""
}

// toKebabCase converts CamelCase to kebab-case
func toKebabCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('-')
			result.WriteRune(r + 32) // to lowercase
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// pluralize converts singular to plural (simple version)
func pluralize(s string) string {
	if s == "" {
		return ""
	}
	return s + "s"
}

// singularize converts plural to singular (simple version)
func singularize(s string) string {
	if strings.HasSuffix(s, "s") {
		return s[:len(s)-1]
	}
	return s
}

// extractCommandMetadata recursively extracts metadata from command and subcommands
// axiom:trace work_item=DEX-205 spec=specs/02-Workflows.md impl=internal/builtin/generate.go
func extractCommandMetadata(cmd *cobra.Command, specPath, baseURL string, doc *openapi3.T, metadata *[]cmdstore.CommandMetadata, baseURLOverride bool) {
	// For each command, check if it's a leaf (operation) or a group
	if cmd.HasSubCommands() {
		// This is a group, recurse into subcommands
		for _, subCmd := range cmd.Commands() {
			extractCommandMetadata(subCmd, specPath, baseURL, doc, metadata, baseURLOverride)
		}
		return
	}

	// This is a leaf command (operation), create metadata.
	// Prefer the exact operation metadata stamped by the generator
	// (pkg/generator annotation keys) — reverse-inferring path/method from
	// command names mangles operationId-less specs (doubled-s paths like
	// /projectss, truncated names like delete-mileston, and wrong base URLs;
	// see DF-007). Name-based inference remains only as a fallback for
	// commands that were not produced by the generator.
	path, method, args := cmd.Annotations[generator.AnnotationOperationPath], cmd.Annotations[generator.AnnotationOperationMethod], []string(nil)
	if path == "" || method == "" {
		path, method, args = extractOperationFromCommandAndSpec(cmd, doc)
	} else {
		args = extractPathParamsFromPath(path)
	}

	// Determine which flags represent request body properties (vs query/header params).
	// QA-MUSTER-041: bodyContentType carries the media type ("json", "form",
	// "multipart") so the reloaded command encodes the body correctly instead
	// of assuming JSON — the form-encoded case used to be dropped entirely.
	bodyFlagToJSON, bodyContentType := extractBodyContract(doc, path, method)

	// Position of every spec-declared parameter (query/header) so a RELOADED
	// command sends it in the right place instead of defaulting to a query
	// param — and so a spec parameter named like one of the CLI's own
	// presentation flags is still persisted (MUSTER-001).
	paramKinds := extractParameterFlagKinds(doc, path, method)

	// Determine if this operation supports multipart
	hasMultipart, multipartFields := detectMultipartOperation(doc, path, method)

	// Resolve the persisted base URL for this operation. An explicit
	// generate-time --base-url (baseURLOverride) is authoritative for EVERY
	// command; otherwise the spec's own operation/path/root servers[0] wins
	// and the resolved run base URL is only the fallback.
	operationBaseURL := baseURL
	if !baseURLOverride {
		if specServerURL := getOperationServerURL(doc, path, method); specServerURL != "" {
			operationBaseURL = specServerURL
		}
	}

	// The persisted store reloads every operation command FLAT at the root
	// (no resource groups), so the grouped example on the cobra command
	// ("openapi-cli projects create-project …") would reference a
	// non-existent group. The generator stamps a flat, verbatim-runnable
	// example; prefer it when present (DF-010).
	example := cmd.Example
	if flat, ok := cmd.Annotations[generator.AnnotationOperationExample]; ok && flat != "" {
		example = flat
	}

	cmdMeta := cmdstore.CommandMetadata{
		Name:        cmd.Name(),
		Use:         cmd.Use,
		Short:       cmd.Short,
		Long:        cmd.Long,
		Example:     example,
		BaseURL:     operationBaseURL,
		Path:        path,
		Method:      method,
		Args:        args,
		ContentType: bodyContentType,
	}

	// Extract flags
	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		flagMeta := cmdstore.FlagMetadata{
			Name:        flag.Name,
			Shorthand:   string(flag.Shorthand),
			Type:        getFlagType(flag),
			Default:     flag.DefValue,
			Description: flag.Usage,
		}

		// MUSTER-001: the CLI's own presentation flags are not part of the
		// request surface and must not be persisted as parameters. But a
		// SPEC-DECLARED parameter that happens to share one of those names IS
		// part of it: DuckBrain's memory API takes `namespace` as a query
		// parameter, and skipping it left every reloaded command unable to
		// address a namespace at all ("unknown flag: --namespace").
		if flag.Name == "output" || flag.Name == "debug" {
			return
		}
		if flag.Name == "namespace" && paramKinds[flag.Name] == "" {
			return
		}

		// Tag file-upload flag for multipart operations
		if hasMultipart {
			if flag.Name == "file" {
				flagMeta.Kind = cmdstore.FlagKindFile
			} else if multipartFields[flag.Name] {
				flagMeta.Kind = cmdstore.FlagKindMultipart
			}
		}

		// Tag body flags so the loader can send them in the request body.
		// QA-MUSTER-041: the generator stamps the spec property name on the
		// flag itself, which survives a collision rename (a `header` property
		// is registered as --header-2). Trust the stamp first; fall back to the
		// spec-derived name map for commands generated before it existed.
		if ann := flag.Annotations[generator.AnnotationBodyProperty]; len(ann) > 0 && ann[0] != "" {
			// Don't override multipart kind with body kind
			if flagMeta.Kind == "" {
				flagMeta.Kind = cmdstore.FlagKindBody
			}
			flagMeta.JSONName = ann[0]
		} else if jsonName, ok := bodyFlagToJSON[flag.Name]; ok {
			// Don't override multipart kind with body kind
			if flagMeta.Kind == "" {
				flagMeta.Kind = cmdstore.FlagKindBody
			}
			flagMeta.JSONName = jsonName
		}

		// QA-MUSTER-036: record required body properties so reloaded commands
		// enforce requestBody.required + the schema required list locally
		// (fail before any network I/O, naming the missing flags). The
		// generator stamps the annotation when the property is required. Only
		// body-kind flags are marked: if a request-body property shares its
		// name with a spec parameter, the parameter owns the flag (DF-MUSTER-9)
		// and the loader's cobra-level requirement applies to the parameter.
		if flagMeta.Kind == cmdstore.FlagKindBody {
			if ann := flag.Annotations[generator.AnnotationRequiredBodyProperty]; len(ann) > 0 && ann[0] == "true" {
				flagMeta.Required = true
			}
		}

		// Tag the raw JSON body flag (--body/-b, DF-MUSTER-5) so the loader
		// sends its value verbatim as the request body instead of routing it
		// as a query parameter. The generator stamps RawBodyAnnotation on
		// commands that registered the flag, so a spec property/parameter
		// that merely shares the name "body" is not mis-tagged.
		if cmd.Annotations[generator.RawBodyAnnotation] == "true" && flag.Name == generator.RawBodyFlagName {
			flagMeta.Kind = cmdstore.FlagKindRawBody
		}

		// DF-023: tag the runtime --auth credential-attachment flag so the
		// loader classifies it as a presentation/runtime flag on reload
		// (never a query parameter). The generator stamps AuthFlagAnnotation
		// only when IT registered the flag, so a spec parameter genuinely
		// named "auth" keeps its natural kind and reaches the server.
		if cmd.Annotations[generator.AuthFlagAnnotation] == "true" && flag.Name == generator.AuthFlagName {
			flagMeta.Kind = cmdstore.FlagKindAuth
		}

		// MUSTER-001: a spec-declared query/header parameter keeps its
		// position on reload. Applied last so it wins over the body default
		// when a request-body property shares the name — the generator gives
		// the parameter ownership of that shared flag (pkg/generator
		// DF-MUSTER-9), so the reloaded command must send it as the parameter.
		if kind, ok := paramKinds[flag.Name]; ok {
			flagMeta.Kind = kind
		}

		cmdMeta.Flags = append(cmdMeta.Flags, flagMeta)
	})

	*metadata = append(*metadata, cmdMeta)
}

// detectMultipartOperation checks if the operation at path+method supports multipart/form-data
// and returns a set of non-file multipart field flag names.
// axiom:trace work_item=DEX-205 spec=specs/02-Workflows.md impl=internal/builtin/generate.go
func detectMultipartOperation(doc *openapi3.T, path, method string) (bool, map[string]bool) {
	if doc == nil || path == "" || method == "" {
		return false, nil
	}
	pathItem := doc.Paths.Find(path)
	if pathItem == nil {
		return false, nil
	}
	operation := pathItem.GetOperation(method)
	if operation == nil || operation.RequestBody == nil || operation.RequestBody.Value == nil {
		return false, nil
	}

	mt := operation.RequestBody.Value.Content.Get("multipart/form-data")
	if mt == nil || mt.Schema == nil || mt.Schema.Value == nil {
		return false, nil
	}

	// Collect non-binary field names
	fields := make(map[string]bool)
	for name, propRef := range mt.Schema.Value.Properties {
		if propRef == nil || propRef.Value == nil {
			continue
		}
		// Skip file/binary fields — those go through --file
		if propRef.Value.Format == "binary" {
			continue
		}
		fields[normalizeFlagName(name)] = true
	}

	return true, fields
}

// extractBodyPropertyNames returns a map from normalized flag name to original
// JSON property name for all request body properties in the given path+method.
// Resolves $ref references (e.g. "#/components/schemas/CreateMilestone") by
// looking up the referenced schema in the document's Components.Schemas map.
// Returns nil if no body schema exists.
// axiom:trace work_item=DEX-205 spec=specs/02-Workflows.md impl=internal/builtin/generate.go
func extractBodyPropertyNames(doc *openapi3.T, path, method string) map[string]string {
	names, _ := extractBodyContract(doc, path, method)
	return names
}

// extractBodyContract returns the body property flag→property map AND the
// request-body media type that produced it.
//
// QA-MUSTER-041: this used to read application/json only. Stripe's spec3
// declares a form-encoded body on 611 of its 612 operations, so every
// persisted command for them came back with no body flags at all — the
// reloaded CLI silently sent Content-Length: 0 no matter what the user typed.
func extractBodyContract(doc *openapi3.T, path, method string) (map[string]string, string) {
	if doc == nil || path == "" || method == "" {
		return nil, ""
	}

	pathItem := doc.Paths.Find(path)
	if pathItem == nil {
		return nil, ""
	}

	operation := pathItem.GetOperation(method)
	if operation == nil || operation.RequestBody == nil || operation.RequestBody.Value == nil {
		return nil, ""
	}

	content := operation.RequestBody.Value.Content
	if content == nil {
		return nil, ""
	}

	// JSON wins when both are declared, matching pkg/openapi's precedence.
	// kin-openapi resolves $ref at parse time when the loader is configured
	// to do so, but when it doesn't, we resolve it manually via
	// resolveRequestBodySchema below.
	for _, ct := range []string{"application/json", "application/x-www-form-urlencoded"} {
		schema := resolveRequestBodySchema(doc, content.Get(ct))
		if schema == nil || len(schema.Properties) == 0 {
			continue
		}
		names := make(map[string]string, len(schema.Properties))
		for propName := range schema.Properties {
			// Normalize the spec property name to match flag naming convention
			normalized := normalizeFlagName(propName)
			names[normalized] = propName // original name → body key
		}
		return names, ct
	}

	// A multipart body with no JSON/form alternative: the loader still needs
	// the media type to know that supplied text fields belong in a multipart
	// body (QA-MUSTER-041).
	if hasMultipart, _ := detectMultipartOperation(doc, path, method); hasMultipart {
		return nil, "multipart/form-data"
	}

	return nil, ""
}

// extractParameterFlagKinds maps every spec-declared operation parameter's
// flag name (normalized exactly like the generator names flags) to the
// position it must be sent in on a RELOADED command: query or header. Path
// parameters are positional args, not flags, so they are omitted.
//
// MUSTER-001: without this, the loader's default branch classified every
// persisted flag as a query parameter — a header parameter was sent in the
// query string — and the persist step could not tell a spec parameter from
// one of the CLI's own presentation flags of the same name.
func extractParameterFlagKinds(doc *openapi3.T, path, method string) map[string]cmdstore.FlagKind {
	kinds := make(map[string]cmdstore.FlagKind)
	if doc == nil || doc.Paths == nil || path == "" || method == "" {
		return kinds
	}
	pathItem := doc.Paths.Find(path)
	if pathItem == nil {
		return kinds
	}
	operation := pathItem.GetOperation(method)
	if operation == nil || operation.Parameters == nil {
		return kinds
	}
	for _, paramRef := range operation.Parameters {
		if paramRef == nil || paramRef.Value == nil {
			continue
		}
		var kind cmdstore.FlagKind
		switch paramRef.Value.In {
		case "query":
			kind = cmdstore.FlagKindQuery
		case "header":
			kind = cmdstore.FlagKindHeader
		default:
			continue
		}
		kinds[normalizeFlagName(paramRef.Value.Name)] = kind
	}
	return kinds
}

// resolveRequestBodySchema resolves the schema for a requestBody content-type
// entry, following $ref references that point into #/components/schemas/...
// This is a fallback for cases where kin-openapi didn't fully resolve the
// $ref at parse time.
func resolveRequestBodySchema(doc *openapi3.T, mt *openapi3.MediaType) *openapi3.Schema {
	if mt == nil || mt.Schema == nil {
		return nil
	}

	if mt.Schema.Value != nil && mt.Schema.Value.Properties != nil && len(mt.Schema.Value.Properties) > 0 {
		return mt.Schema.Value
	}

	// Resolution via kin-openapi may have populated Value even for a $ref;
	// check if there's a $ref we need to follow manually.
	if mt.Schema.Ref != "" && strings.HasPrefix(mt.Schema.Ref, "#/components/schemas/") {
		schemaName := strings.TrimPrefix(mt.Schema.Ref, "#/components/schemas/")
		if doc.Components != nil && doc.Components.Schemas != nil {
			if refSchema, ok := doc.Components.Schemas[schemaName]; ok && refSchema != nil && refSchema.Value != nil {
				return refSchema.Value
			}
		}
	}

	return nil
}

// normalizeFlagName converts a camelCase name to kebab-lower flag name.
// axiom:trace work_item=DEX-205 spec=specs/02-Workflows.md impl=internal/builtin/generate.go
func normalizeFlagName(name string) string {
	var result strings.Builder
	for i, r := range name {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				result.WriteRune('-')
			}
			result.WriteRune(r + 32) // to lowercase
		} else {
			result.WriteRune(r)
		}
	}
	return strings.ToLower(result.String())
}

// getFlagType determines the type of a flag
func getFlagType(flag *pflag.Flag) string {
	switch flag.Value.Type() {
	case "string":
		return "string"
	case "int":
		return "int"
	case "bool":
		return "bool"
	case "stringSlice":
		return "array"
	default:
		return "string"
	}
}

// computeSpecHash calculates a hash for the spec data bytes.
// Accepts raw spec data to work with both file and URL sources.
func computeSpecHash(data []byte) string {
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)[:16]
}

// persistCommands saves command metadata to storage for the given
// (canonicalized) profile. An empty profile writes the legacy profile-less
// store. The output path is taken from cfg.PersistedCommandsPath when set, so
// tests can redirect writes to a temp directory; otherwise it follows the
// per-profile namespacing contract (DF-060).
func persistCommands(metadata *cmdstore.StoredData, cfg *config.Config, profile string) error {
	dataPath := resolveStoreForProfile(cfg, profile)
	store := cmdstore.NewCommandStore(dataPath)
	return store.Save(metadata)
}

// warnOnOverwrite checks the existing persisted store for the given
// (canonicalized) profile and prints a warning if it contains commands from
// a different spec (different spec_hash). The warning names the profile
// whose commands are being replaced (DF-060); profile-less overwrites keep
// the historical wording.
func warnOnOverwrite(metadata *cmdstore.StoredData, cfg *config.Config, profile string) error {
	dataPath := resolveStoreForProfile(cfg, profile)
	store := cmdstore.NewCommandStore(dataPath)
	existing := store.List()
	if existing == nil || existing.SpecHash == "" {
		return nil
	}
	if existing.SpecHash != metadata.SpecHash {
		if profile != "" {
			fmt.Fprintf(os.Stderr, "Warning: overwriting persisted commands from a different spec for profile %q (existing hash: %s, new hash: %s)\n",
				profile, existing.SpecHash, metadata.SpecHash)
		} else {
			fmt.Fprintf(os.Stderr, "Warning: overwriting persisted commands from a different spec (existing hash: %s, new hash: %s)\n",
				existing.SpecHash, metadata.SpecHash)
		}
	}
	return nil
}

// listPersistedStore prints the current persisted store info — including the
// profile it belongs to (DF-060) — followed by the full command listing
// grouped by HTTP method (DF-061): the listing is the discovery surface the
// generate hint points at, so a user can find a generated command's name
// without guessing.
func listPersistedStore(cfg *config.Config, profile string) error {
	dataPath := resolveStoreForProfile(cfg, profile)
	store := cmdstore.NewCommandStore(dataPath)
	sd := store.List()
	profileDisplay := profile
	if profile == "" {
		profileDisplay = "(none — legacy profile-less store)"
	}
	fmt.Printf("Profile:      %s\n", profileDisplay)
	fmt.Printf("Store path:   %s\n", dataPath)
	if sd == nil || len(sd.Commands) == 0 {
		fmt.Println("No persisted commands found.")
		return nil
	}
	fmt.Printf("Spec path:    %s\n", sd.SpecPath)
	fmt.Printf("Spec hash:    %s\n", sd.SpecHash)
	fmt.Printf("Generated at: %s\n", sd.GeneratedAt.Format(time.RFC3339))
	fmt.Printf("Command count: %d\n", len(sd.Commands))
	fmt.Print(renderCommandListing(sd))
	return nil
}

// renderCommandListing renders every persisted command grouped by HTTP
// method, one "METHOD path → name" entry per operation, deterministically
// sorted. It is a pure function so tests can assert the enumeration without
// capturing stdout. Names fall back to Use when Name is empty (legacy
// stores), so the listing always shows something runnable.
func renderCommandListing(sd *cmdstore.StoredData) string {
	if sd == nil || len(sd.Commands) == 0 {
		return ""
	}

	byMethod := make(map[string][]cmdstore.CommandMetadata)
	methods := []string{}
	for _, c := range sd.Commands {
		m := strings.ToUpper(c.Method)
		if m == "" {
			m = "UNKNOWN"
		}
		if !containsString(methods, m) {
			methods = append(methods, m)
		}
		byMethod[m] = append(byMethod[m], c)
	}
	sort.Slice(methods, func(i, j int) bool {
		oi, oj := methodOrder(methods[i]), methodOrder(methods[j])
		if oi != oj {
			return oi < oj
		}
		return methods[i] < methods[j]
	})

	var b strings.Builder
	fmt.Fprintf(&b, "Commands (%d):\n", len(sd.Commands))
	for _, m := range methods {
		cmds := byMethod[m]
		sort.Slice(cmds, func(i, j int) bool {
			pi, pj := cmds[i].Path, cmds[j].Path
			if pi != pj {
				return pi < pj
			}
			return cmds[i].Name < cmds[j].Name
		})
		fmt.Fprintf(&b, "  %s:\n", m)
		for _, c := range cmds {
			name := c.Name
			if name == "" {
				name = c.Use
			}
			fmt.Fprintf(&b, "    %-40s → %s\n", c.Path, name)
		}
	}
	return b.String()
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// flattenLeafCommands collects the leaf (operation) commands from the
// generator's grouped command tree, in declaration order — the same commands
// commandsToMetadata persists.
func flattenLeafCommands(commands []*cobra.Command) []*cobra.Command {
	var leaves []*cobra.Command
	var walk func(cmd *cobra.Command)
	walk = func(cmd *cobra.Command) {
		if cmd == nil {
			return
		}
		if cmd.HasSubCommands() {
			for _, sub := range cmd.Commands() {
				walk(sub)
			}
			return
		}
		leaves = append(leaves, cmd)
	}
	for _, c := range commands {
		walk(c)
	}
	return leaves
}

// generateRegistrationSummary renders the post-registration summary printed
// by `generate` after its commands are persisted and added to the root: one
// line per TOP-LEVEL generated command — which is a resource GROUP, not an
// operation (REVIEW-MUSTER-17: these used to be labeled "Registered command",
// so a 22-operation spec read as 6 "commands") — followed by the single
// registered-command total and a preview of the operation names.
//
// The total is derived from the same command slice that was registered
// (flattenLeafCommands walks it exactly once), so it always agrees with the
// "Command count" that `generate --list` reports for the persisted store.
func generateRegistrationSummary(commands []*cobra.Command) string {
	leaves := flattenLeafCommands(commands)

	var b strings.Builder
	for _, group := range commands {
		fmt.Fprintf(&b, "✓ Registered command group: %s\n", group.Name())
	}

	fmt.Fprintf(&b, "\n✓ Success! %d commands registered and persisted\n", len(leaves))
	fmt.Fprintf(&b, "Commands:\n")
	preview := leaves
	if len(preview) > 10 {
		preview = preview[:10]
	}
	for _, leaf := range preview {
		fmt.Fprintf(&b, "  - %s\n", leaf.Name())
	}
	if extra := len(leaves) - len(preview); extra > 0 {
		fmt.Fprintf(&b, "  ... and %d more\n", extra)
	}
	fmt.Fprintf(&b, "Run 'openapi-cli generate --list' to enumerate every persisted command\n")
	fmt.Fprintf(&b, "Commands will load automatically on next CLI start\n")
	return b.String()
}

// clearPersistedStore removes the persisted store file for the given
// (canonicalized) profile. An empty profile clears the legacy profile-less
// store; a profile's clear never touches another profile's — or the legacy —
// commands.
func clearPersistedStore(cfg *config.Config, profile string) error {
	dataPath := resolveStoreForProfile(cfg, profile)
	store := cmdstore.NewCommandStore(dataPath)
	if err := store.Clear(); err != nil {
		return fmt.Errorf("clear store: %w", err)
	}
	fmt.Printf("Persisted command store cleared.\n")
	return nil
}

// defaultStoreDataDir returns the XDG data directory that hosts the
// openapi-cli command store: $XDG_DATA_HOME, falling back to
// $HOME/.local/share.
func defaultStoreDataDir() string {
	if dataDir := os.Getenv("XDG_DATA_HOME"); dataDir != "" {
		return dataDir
	}
	return filepath.Join(os.Getenv("HOME"), ".local", "share")
}

// legacyStorePath returns the historical, profile-less store location:
// $XDG_DATA_HOME/openapi-cli/commands.json. Profile-less invocations keep
// using it (DF-060): their behavior is unchanged, and any legacy store left
// at this path stays theirs — nothing migrates or deletes it.
func legacyStorePath(dataDir string) string {
	return filepath.Join(dataDir, "openapi-cli", "commands.json")
}

// profileStorePath returns the per-profile store location (DF-060 contract
// option (a)): $XDG_DATA_HOME/openapi-cli/profiles/<profile>/commands.json.
// Namespacing the store per profile lets two APIs generated under two
// profiles coexist instead of the second generate deleting the first
// profile's commands.
func profileStorePath(dataDir, profile string) string {
	return filepath.Join(dataDir, "openapi-cli", "profiles", profile, "commands.json")
}

// isValidStoreProfileName reports whether name is filesystem-safe for the
// per-profile store path. Profile names come from flags, env vars and the
// config file — none of which are pre-validated here — so the store path
// never embeds values that could traverse directories or collide with the
// layout itself.
func isValidStoreProfileName(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for i, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
		// A name must start with an alphanumeric character, not '-' or '_'.
		if i == 0 && (r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// ensureStoreProfileName canonicalizes a resolved profile name for store
// use: trimmed and lowercased (matching the configuration loader's
// case-insensitive profile keys). An empty name is allowed — it selects the
// legacy profile-less store. Any non-empty name that is not
// filesystem-safe is an error for commands that WRITE the store; read-only
// callers resolve through resolveStoreForProfile instead, which falls back
// to the legacy path so a bad value can never crash startup.
func ensureStoreProfileName(profile string) (string, error) {
	profile = strings.ToLower(strings.TrimSpace(profile))
	if profile == "" {
		return "", nil
	}
	if !isValidStoreProfileName(profile) {
		return "", fmt.Errorf("invalid profile name %q for the command store: profile names must be lowercase letters, digits, '-' or '_' and at most 64 characters", profile)
	}
	return profile, nil
}

// resolveStoreForProfile returns the on-disk path used to store generated
// command metadata for the given profile (already canonicalized). Honours
// cfg.PersistedCommandsPath when set. Otherwise: a valid non-empty profile
// selects the per-profile store profiles/<profile>/commands.json; no profile
// (or an unusable profile name in read-only contexts) selects the legacy
// global store, so profile-less behavior is bit-for-bit unchanged.
func resolveStoreForProfile(cfg *config.Config, profile string) string {
	if cfg != nil && cfg.PersistedCommandsPath != "" {
		return cfg.PersistedCommandsPath
	}
	profile = strings.ToLower(strings.TrimSpace(profile))
	if isValidStoreProfileName(profile) {
		return profileStorePath(defaultStoreDataDir(), profile)
	}
	return legacyStorePath(defaultStoreDataDir())
}

// profileFlagFromArgv scans os.Args for an explicitly set --profile flag and
// returns its value. It handles both --profile pa and --profile=pa, stops at
// the "--" end-of-flags separator, and reports ok=false when the flag is not
// present. The returned value is NOT validated or lowercased — callers do
// that. The scan can misattribute in pathological invocations (a flag that
// consumes "--profile" as its value); the executed-command paths use
// config.ResolveProfile on the parsed flag set instead, which is exact.
func profileFlagFromArgv() (value string, ok bool) {
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			break
		}
		if arg == "--"+config.ProfileFlagName {
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				return args[i+1], true
			}
			return "", true
		}
		if prefix := "--" + config.ProfileFlagName + "="; strings.HasPrefix(arg, prefix) {
			return strings.TrimPrefix(arg, prefix), true
		}
	}
	return "", false
}

// resolveActiveStoreProfile mirrors the profile resolution order of
// config.ResolveProfile (--profile flag > MUSTER_PROFILE > persisted
// default_profile) for callers that have no executed *cobra.Command yet:
// the construction-time persisted-command loader reads os.Args directly.
func resolveActiveStoreProfile(cfg *config.Config) string {
	if value, ok := profileFlagFromArgv(); ok {
		if name := strings.ToLower(strings.TrimSpace(value)); name != "" {
			return name
		}
	}
	if name := strings.ToLower(strings.TrimSpace(os.Getenv(config.ProfileEnvVar))); name != "" {
		return name
	}
	if cfg != nil {
		if name := strings.ToLower(strings.TrimSpace(cfg.DefaultProfile)); name != "" {
			return name
		}
	}
	return ""
}

// resolvePersistedCommandsPath returns the on-disk path used to store
// generated command metadata, resolving the active profile the same way
// config.ResolveProfile does. Honours cfg.PersistedCommandsPath when set,
// otherwise: with an active profile the path is $XDG_DATA_HOME/openapi-cli/
// profiles/<profile>/commands.json (DF-060); without one it is the legacy
// $XDG_DATA_HOME/openapi-cli/commands.json.
//
// The legacy store is NOT migrated: it stays exactly where it is and
// continues to belong to profile-less invocations; each profile owns its own
// file (or an empty one until it generates), so no profile's generate can
// delete another profile's — or the legacy — commands.
func resolvePersistedCommandsPath(cfg *config.Config) string {
	return resolveStoreForProfile(cfg, resolveActiveStoreProfile(cfg))
}
