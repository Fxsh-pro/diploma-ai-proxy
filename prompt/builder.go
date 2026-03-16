// Package prompt builds messages sent to the LLM.
// The system prompt text lives in ../SYSTEM_PROMPT.md and is embedded at build time.
package prompt

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed system_prompt.txt
var systemPrompt string

// System returns the static system prompt.
func System() string {
	return systemPrompt
}

// UserMessage builds the user turn for an initial generation request.
func UserMessage(userPrompt string) string {
	return fmt.Sprintf("Создай граф по следующему описанию:\n%s", userPrompt)
}

// RefinementMessage builds the user turn when refining an existing graph.
func RefinementMessage(userPrompt string, currentGraph json.RawMessage) string {
	return fmt.Sprintf(
		"Текущий граф:\n%s\n\nВнеси следующие изменения:\n%s",
		string(currentGraph),
		userPrompt,
	)
}

// RetryMessage builds the user turn after a failed validation, asking the model to fix errors.
func RetryMessage(previousUserPrompt string, badGraph json.RawMessage, errors []string) string {
	var sb strings.Builder

	sb.WriteString("Граф не прошёл валидацию. Исправь ТОЛЬКО перечисленные ошибки — всё остальное оставь без изменений.\n\n")

	sb.WriteString("ОШИБКИ ДЛЯ ИСПРАВЛЕНИЯ:\n")
	for i, e := range errors {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, e))
	}

	sb.WriteString("\nПЕРЕД ОТПРАВКОЙ ПРОВЕРЬ:\n")
	sb.WriteString("- сумма весов исходящих рёбер каждого узла = ровно 1.0\n")
	sb.WriteString("- рёбра из CHECK-узла имеют condition \"PASS\" или \"FAIL\" (не \"ANY\")\n")
	sb.WriteString("- все id в from/to существуют в nodes\n")
	sb.WriteString("- нумерация узлов без пропусков, начиная с 1\n")
	sb.WriteString("- ровно один START-узел (id=1), минимум один TERMINAL\n")
	sb.WriteString("- поля generate:[], checks:[], extract:[] у не-GENERATE/CHECK/HTTP-узлов\n")
	sb.WriteString("- ответ содержит ТОЛЬКО JSON, без markdown и комментариев\n")

	sb.WriteString("\nИСХОДНЫЙ ЗАПРОС ПОЛЬЗОВАТЕЛЯ:\n")
	sb.WriteString(previousUserPrompt)

	sb.WriteString("\n\nНЕВАЛИДНЫЙ ГРАФ (исправь его):\n")
	sb.Write(badGraph)

	return sb.String()
}
