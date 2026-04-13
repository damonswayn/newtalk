package lsp

import (
	"sort"
	"strings"
)

type builtinEntry struct {
	hover string
	kind  int
}

var builtinEntries = map[string]builtinEntry{
	"print":                {hover: "builtin print(args...) -> Nil\nPrint arguments without a trailing newline.", kind: 3},
	"println":              {hover: "builtin println(args...) -> Nil\nPrint arguments followed by a newline.", kind: 3},
	"readLine":             {hover: "builtin readLine -> String | Nil\nRead one line from stdin, or nil at EOF.", kind: 3},
	"clock":                {hover: "builtin clock() -> Float\nSeconds since the Unix epoch.", kind: 3},
	"exit":                 {hover: "builtin exit(code?) -> Nil\nExit the current process with an optional integer status code.", kind: 3},
	"Math":                 {hover: "module Math\nNumeric constants and helpers such as pi, e, floor, ceil, round, abs, min, max, pow, and random.", kind: 9},
	"JSON":                 {hover: "module JSON\nJSON.parse(string) and JSON.stringify(value).", kind: 9},
	"HTTP":                 {hover: "module HTTP\nHTTP.get(url) and HTTP.post(url, body, contentType?).", kind: 9},
	"Env":                  {hover: "module Env\nEnv.get(name), Env.set(name, value), and Env.all().", kind: 9},
	"Process":              {hover: "module Process\nProcess.exec(command) and Process.args().", kind: 9},
	"FileStream":           {hover: "class FileStream\nOpen, create, and browse file streams.", kind: 7},
	"Message":              {hover: "type Message\nUsed by doesNotUnderstand handlers to inspect and forward the original send.", kind: 7},
	"respondsTo":           {hover: "reflection respondsTo(selector) -> Bool\nReturn true if the receiver understands the selector.", kind: 3},
	"perform":              {hover: "reflection perform(selector, ...) -> Dynamic\nDynamically send a selector with inline arguments.", kind: 3},
	"performWithArguments": {hover: "reflection performWithArguments(selector, args) -> Dynamic\nDynamically send a selector with an argument array.", kind: 3},
	"className":            {hover: "reflection className -> String\nUser-facing runtime type name.", kind: 3},
	"selectors":            {hover: "reflection selectors -> Array\nArray of symbols understood by the receiver.", kind: 3},
	"name":                 {hover: "browser name -> String\nName of a class or module object.", kind: 3},
	"superclass":           {hover: "browser superclass -> Class | Nil\nSuperclass of a class object, or nil.", kind: 3},
	"instanceSelectors":    {hover: "browser instanceSelectors -> Array\nVisible instance-side selectors on a class object.", kind: 3},
	"classSelectors":       {hover: "browser classSelectors -> Array\nVisible class-side selectors on a class object.", kind: 3},
	"protocols":            {hover: "browser protocols -> Array\nDeclared protocols adopted by a class object.", kind: 3},
	"methodSource":         {hover: "browser methodSource(selector) -> String | Nil\nSource for an instance-side method, if available.", kind: 3},
	"classMethodSource":    {hover: "browser classMethodSource(selector) -> String | Nil\nSource for a class-side method, if available.", kind: 3},
	"defines":              {hover: "browser defines(selector) -> Bool\nTrue if the instance-side method is defined directly on this class.", kind: 3},
	"definesClass":         {hover: "browser definesClass(selector) -> Bool\nTrue if the class-side method is defined directly on this class.", kind: 3},
}

var builtinModuleMembers = map[string][]CompletionItem{
	"Math": {
		{Label: "abs", Kind: 3, Detail: "module method Math.abs"},
		{Label: "ceil", Kind: 3, Detail: "module method Math.ceil"},
		{Label: "e", Kind: 21, Detail: "module constant Math.e"},
		{Label: "floor", Kind: 3, Detail: "module method Math.floor"},
		{Label: "max", Kind: 3, Detail: "module method Math.max"},
		{Label: "min", Kind: 3, Detail: "module method Math.min"},
		{Label: "pi", Kind: 21, Detail: "module constant Math.pi"},
		{Label: "pow", Kind: 3, Detail: "module method Math.pow"},
		{Label: "random", Kind: 3, Detail: "module method Math.random"},
		{Label: "round", Kind: 3, Detail: "module method Math.round"},
	},
	"JSON": {
		{Label: "parse", Kind: 3, Detail: "module method JSON.parse"},
		{Label: "stringify", Kind: 3, Detail: "module method JSON.stringify"},
	},
	"HTTP": {
		{Label: "get", Kind: 3, Detail: "module method HTTP.get"},
		{Label: "post", Kind: 3, Detail: "module method HTTP.post"},
	},
	"Env": {
		{Label: "all", Kind: 3, Detail: "module method Env.all"},
		{Label: "get", Kind: 3, Detail: "module method Env.get"},
		{Label: "set", Kind: 3, Detail: "module method Env.set"},
	},
	"Process": {
		{Label: "args", Kind: 3, Detail: "module method Process.args"},
		{Label: "exec", Kind: 3, Detail: "module method Process.exec"},
	},
}

var classBrowserMembers = []CompletionItem{
	{Label: "classMethodSource", Kind: 3, Detail: "browser classMethodSource(selector) -> String | Nil"},
	{Label: "classSelectors", Kind: 3, Detail: "browser classSelectors -> Array"},
	{Label: "defines", Kind: 3, Detail: "browser defines(selector) -> Bool"},
	{Label: "definesClass", Kind: 3, Detail: "browser definesClass(selector) -> Bool"},
	{Label: "instanceSelectors", Kind: 3, Detail: "browser instanceSelectors -> Array"},
	{Label: "methodSource", Kind: 3, Detail: "browser methodSource(selector) -> String | Nil"},
	{Label: "name", Kind: 3, Detail: "browser name -> String"},
	{Label: "perform", Kind: 3, Detail: "reflection perform(selector, ...) -> Dynamic"},
	{Label: "performWithArguments", Kind: 3, Detail: "reflection performWithArguments(selector, args) -> Dynamic"},
	{Label: "protocols", Kind: 3, Detail: "browser protocols -> Array"},
	{Label: "respondsTo", Kind: 3, Detail: "reflection respondsTo(selector) -> Bool"},
	{Label: "selectors", Kind: 3, Detail: "reflection selectors -> Array"},
	{Label: "superclass", Kind: 3, Detail: "browser superclass -> Class | Nil"},
}

var builtinClassObjectMembers = map[string][]CompletionItem{
	"FileStream": append([]CompletionItem{
		{Label: "create", Kind: 3, Detail: "class method FileStream.create"},
		{Label: "exists", Kind: 3, Detail: "class method FileStream.exists"},
		{Label: "open", Kind: 3, Detail: "class method FileStream.open"},
	}, classBrowserMembers...),
}

func builtinHover(token string) (string, bool) {
	value, ok := builtinEntries[token]
	if !ok {
		return "", false
	}
	return value.hover, true
}

func builtinCompletionItems(prefix string) []CompletionItem {
	labels := make([]string, 0, len(builtinEntries))
	for label := range builtinEntries {
		if prefix != "" && !strings.HasPrefix(label, prefix) {
			continue
		}
		labels = append(labels, label)
	}
	sort.Strings(labels)

	items := make([]CompletionItem, 0, len(labels))
	for _, label := range labels {
		entry := builtinEntries[label]
		detail := entry.hover
		if idx := strings.IndexByte(detail, '\n'); idx >= 0 {
			detail = detail[:idx]
		}
		items = append(items, CompletionItem{
			Label:  label,
			Kind:   entry.kind,
			Detail: detail,
		})
	}
	return items
}

func builtinMemberCompletionItems(receiver, prefix string) []CompletionItem {
	var source []CompletionItem
	if items, ok := builtinModuleMembers[receiver]; ok {
		source = items
	} else if items, ok := builtinClassObjectMembers[receiver]; ok {
		source = items
	}
	if len(source) == 0 {
		return nil
	}

	items := make([]CompletionItem, 0, len(source))
	for _, item := range source {
		if prefix != "" && !strings.HasPrefix(item.Label, prefix) {
			continue
		}
		items = append(items, item)
	}
	return items
}

// IsBuiltinName returns true if the given name is a builtin identifier
// that should not be renamed.
func IsBuiltinName(name string) bool {
	_, ok := builtinEntries[name]
	return ok
}
