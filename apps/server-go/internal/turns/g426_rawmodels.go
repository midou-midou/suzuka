package turns

// G426: ai-model.ts getRawAIModel's google and deepseek cases, for the tool
// model's background calls (toolgen), which woke Node for them.

import (
	"suzuka/apps/server-go/pkg/ai/deepseek"
	"suzuka/apps/server-go/pkg/ai/google"
	"suzuka/apps/server-go/pkg/ai/provider"
	"suzuka/apps/server-go/pkg/ai/providerutils"
)

// GoogleRawModel is createGoogleGenerativeAI({apiKey, baseURL: baseURL ||
// undefined, fetch: wrapFetchWithGoogleThinkingLevelFallback(fetch)})(modelId).
func GoogleRawModel(apiKey *string, baseURL, modelID string, fetch providerutils.FetchFunc) provider.LanguageModel {
	return google.New(google.Settings{APIKey: apiKey, BaseURL: baseURL, Fetch: googleThinkingLevelFallback(fetch)}).LanguageModel(modelID)
}

// DeepSeekRawModel is createDeepSeekLanguageModel({provider, modelId,
// fetch}): the Responses branch for the official Responses models, else
// createDeepSeek (the SDK's text-only user messages).
func DeepSeekRawModel(apiKey *string, baseURL, modelID string, fetch providerutils.FetchFunc) provider.LanguageModel {
	if supportsDeepSeekResponsesAPI(modelID) {
		return newDeepSeekResponsesModel(apiKey, baseURL, modelID, fetch)
	}
	return deepseek.New(deepseek.Settings{APIKey: apiKey, BaseURL: baseURL, Fetch: fetch}).Chat(modelID)
}
