package main

import (
	"context"
	"fmt"
	"os"

	"github.com/sashabaranov/go-openai"
)

func AiChat(roleSystem string, roleUser string) (string, int, error) {
	apiKey := os.Getenv("OPENAI_PROJECT_KEY")
	client := openai.NewClient(apiKey)

	req := openai.ChatCompletionRequest{
		Model: openai.GPT5,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: roleSystem,
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: roleUser,
			},
		},
	}

	resp, err := client.CreateChatCompletion(context.TODO(), req)
	if err != nil {
		return "", 0, err
	}

	return resp.Choices[0].Message.Content, resp.Usage.TotalTokens, nil
}

func promptAI(prompt string, db *VectorDB) (string, int, error) {
	possibleCourses := ""

	closematches := db.Query(prompt)
	for _, match := range closematches {
		possibleCourses = possibleCourses + match + "\n"
	}

	aiAnswer, tokenUse2, err := AiChat(possibleCourses, prompt)
	if err != nil {
		fmt.Println(err)
	}
	return aiAnswer, tokenUse2, nil
}
