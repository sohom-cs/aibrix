/*
Copyright 2025 The Aibrix Team.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package tokenizer

import (
	"context"
	"encoding/json"
)

// Tokenizer is the basic tokenizer interface for backward compatibility
type Tokenizer interface {
	TokenizeInputText(string) ([]byte, error)
}

// ContextTokenizer optionally supports canceling text tokenization while retaining
// the tokenizer's configured options. Existing Tokenizer implementations need not
// implement this interface.
type ContextTokenizer interface {
	Tokenizer
	TokenizeInputTextWithContext(context.Context, string) ([]byte, error)
}

// ExtendedTokenizer represents an extended tokenizer interface with advanced features
// Advanced features include:
//   - Context-aware tokenization with cancellation support
//   - Tokenization with custom options (special tokens, generation prompts)
//   - Detokenization support for converting tokens back to text
//
// TODO: Consider simplifying the interface hierarchy by removing this intermediate layer
// if only remoteTokenizer needs these advanced features
type ExtendedTokenizer interface {
	Tokenizer // Embed existing interface for backward compatibility

	// TokenizeWithOptions performs tokenization with advanced options
	TokenizeWithOptions(ctx context.Context, input TokenizeInput) (*TokenizeResult, error)

	// Detokenize converts tokens back to text
	Detokenize(ctx context.Context, tokens []int) (string, error)
}

// remoteTokenizer interface extends ExtendedTokenizer with remote-specific methods
type remoteTokenizer interface {
	ExtendedTokenizer
	GetEndpoint() string
	IsHealthy(ctx context.Context) bool
	Close() error
}

// engineAdapter handles engine-specific differences for remote tokenizers
type engineAdapter interface {
	// Request preparation
	PrepareTokenizeRequest(input TokenizeInput) (interface{}, error)
	PrepareDetokenizeRequest(tokens []int) (interface{}, error)

	// Response parsing
	ParseTokenizeResponse(data []byte) (*TokenizeResult, error)
	ParseDetokenizeResponse(data []byte) (string, error)

	// Endpoint information
	GetTokenizePath() string
	GetDetokenizePath() string

	// Capabilities
	SupportsTokenization() bool
	SupportsDetokenization() bool
	SupportsChat() bool
}

// RenderTokenizer is implemented by tokenizers whose engine can return the prompt tokens of a
// Responses or Messages request. The engine turns those bodies into chat messages by its own
// rules, so a tokenize endpoint can't be asked for them.
type RenderTokenizer interface {
	// CanRender reports whether the engine may render this type of request. It is false once
	// the engine has answered that it has no endpoint for the type.
	CanRender(inputType TokenizeInputType) bool
	// Render returns the tokens of the prompt the engine builds from the client's body.
	Render(ctx context.Context, inputType TokenizeInputType, body []byte) (*TokenizeResult, error)
}

// renderAdapter is the engine-specific part of RenderTokenizer.
type renderAdapter interface {
	PrepareRenderRequest(inputType TokenizeInputType, body []byte) (path string, request json.RawMessage, err error)
	ParseRenderResponse(data []byte) (*TokenizeResult, error)
}
