package chat

import "context"

type MessageCategory string

const (
	CategorySupport   MessageCategory = "support"
	CategoryTechnical MessageCategory = "technical"
	CategoryBilling   MessageCategory = "billing"
	CategoryGeneral   MessageCategory = "general"
)

var categoryDescriptions = map[MessageCategory]string{
	CategorySupport:   "помощь пользователю жалоба не работает ошибка проблема поддержка обращение",
	CategoryTechnical: "технический вопрос баг ошибка кода API интеграция разработка программирование",
	CategoryBilling:   "оплата счёт тариф деньги платёж подписка стоимость цена",
	CategoryGeneral:   "общий вопрос информация справка",
}

// ClassifyByEmbedding classifies a message into a category using cosine similarity.
// Falls back to CategoryGeneral if all scores are below 0.5.
func ClassifyByEmbedding(ctx context.Context, embedder IntentEmbedder, message string) (MessageCategory, float32, error) {
	msgVec, err := embedder.Embed(ctx, message)
	if err != nil {
		return CategoryGeneral, 0, err
	}

	var bestCat MessageCategory = CategoryGeneral
	var bestScore float32 = 0

	for cat, desc := range categoryDescriptions {
		catVec, err := embedder.Embed(ctx, desc)
		if err != nil {
			continue
		}
		score := cosineSim(msgVec, catVec)
		if score > bestScore {
			bestScore = score
			bestCat = cat
		}
	}

	if bestScore < 0.5 {
		return CategoryGeneral, bestScore, nil
	}
	return bestCat, bestScore, nil
}
