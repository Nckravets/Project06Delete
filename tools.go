package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/sashabaranov/go-openai"
	"github.com/sashabaranov/go-openai/jsonschema"
)

var dialogue = []openai.ChatCompletionMessage{}

func GetPossibleCourses(tc openai.ToolCall, db *VectorDB) string {
	args := map[string]interface{}{}
	err := json.Unmarshal([]byte(tc.Function.Arguments), &args)
	if err != nil {
		log.Fatalln("json.Unmarshal: ", err)
	}
	switch tc.Function.Name {
	case "get_possible_courses_for_professor":
		Professor := args["professor"].(string)
		aiAnswer, token, err := promptAI("List the courses taught by"+Professor, db)
		if err != nil {
			log.Fatal("promptAI: ", err)
		}
		log.Printf("Used %d tokens for course lookup\n", token)
		return aiAnswer

	case "get_possible_courses_for_class_name":
		ClassName := args["class_name"].(string)
		aiAnswer, token, err := promptAI("List the courses with the class name "+ClassName, db)
		if err != nil {
			log.Fatal("promptAI: ", err)
		}
		log.Printf("Used %d tokens for course lookup\n", token)
		return aiAnswer

	case "get_all_courses_in_building":
		BuildingName := args["building_name"].(string)
		aiAnswer, token, err := promptAI("List all courses scheduled in the building "+BuildingName, db)
		if err != nil {
			log.Fatal("promptAI: ", err)
		}
		log.Printf("Used %d tokens for course lookup\n", token)
		return aiAnswer
	case "general_query":
		aiAnswer, token, err := promptAI("General course information query: ", db)
		if err != nil {
			log.Fatal("promptAI: ", err)
		}
		log.Printf("Used %d tokens for course lookup\n", token)
		return aiAnswer
	default:
		log.Fatal("unknown function name")
	}

	return ""
}

func PromptTools(db *VectorDB, userPrompt string) string {
	params := jsonschema.Definition{
		Type: jsonschema.Object,
		Properties: map[string]jsonschema.Definition{
			"professor": {
				Type:        jsonschema.String,
				Description: "The name of the Professor to get courses for",
			},
			"class_name": {
				Type:        jsonschema.String,
				Description: "class name or department name",
			},
			"building_name": {
				Type:        jsonschema.String,
				Description: "building name",
			},
			//Required: []string{"professor"},
		},
	}

	//TOOOLS
	// Make a function using those parameters
	f1 := openai.FunctionDefinition{
		Name:        "get_possible_courses_for_professor",
		Description: "Get possible courses for a given Professor",
		Parameters:  params,
	}
	// Make a tool using the function
	t1 := openai.Tool{
		Type:     openai.ToolTypeFunction,
		Function: &f1,
	}
	f2 := openai.FunctionDefinition{
		Name:        "get_possible_courses_for_class_name",
		Description: "Get possible courses for a given class name",
		Parameters:  params,
	}
	// Make a tool using the function
	t2 := openai.Tool{
		Type:     openai.ToolTypeFunction,
		Function: &f2,
	}
	f3 := openai.FunctionDefinition{
		Name:        "get_all_courses_in_building",
		Description: "Get all courses scheduled in a given building",
		Parameters:  params,
	}
	// Make a tool using the function
	t3 := openai.Tool{
		Type:     openai.ToolTypeFunction,
		Function: &f3,
	}
	f4 := openai.FunctionDefinition{
		Name:        "general_query",
		Description: "General query for course information",
		Parameters:  params,
	}
	// Make a tool using the function
	t4 := openai.Tool{
		Type:     openai.ToolTypeFunction,
		Function: &f4,
	}

	//DIALOGUE
	chat := []openai.ChatCompletionMessage{
		{
			Role:    openai.ChatMessageRoleUser,
			Content: "You are an AI assistant that helps users find university course information based on professor names, class names, and building locations. You have access to tools that can retrieve possible courses based on these criteria. When a user asks a question, determine which tool to use to get the relevant course information.",
		},
		{
			Role:    openai.ChatMessageRoleUser,
			Content: userPrompt,
		},
	}
	dialogue = append(dialogue, chat...)
	req := openai.ChatCompletionRequest{
		Model:    openai.GPT5,
		Messages: dialogue,
		Tools:    []openai.Tool{t1, t2, t3, t4},
	}

	client := openai.NewClient(os.Getenv("OPENAI_PROJECT_KEY"))
	resp, err := client.CreateChatCompletion(context.TODO(), req)
	if err != nil {
		log.Fatal("CreateChatCompletion: ", err)
	}
	msg := resp.Choices[0].Message
	// if len(msg.ToolCalls) < 1 {
	// 	log.Println("expected at least one tool call")
	// 	return ""
	// }
	dialogue = append(dialogue, msg)

	//loop over all tool calls
	for _, toolCall := range msg.ToolCalls {
		newmsg := openai.ChatCompletionMessage{
			Role:       openai.ChatMessageRoleTool,
			Content:    GetPossibleCourses(toolCall, db),
			Name:       toolCall.Function.Name,
			ToolCallID: toolCall.ID,
		}
		dialogue = append(dialogue, newmsg)
	}

	newreq := openai.ChatCompletionRequest{
		Model:    openai.GPT5,
		Messages: dialogue,
		Tools:    []openai.Tool{t1, t2},
	}
	resp, err = client.CreateChatCompletion(context.TODO(), newreq)
	if err != nil {
		log.Fatal(err)
	}
	dialogue = append(dialogue, resp.Choices[0].Message)
	return resp.Choices[0].Message.Content

}
