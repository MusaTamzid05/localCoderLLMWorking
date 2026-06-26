package llm

import (
    "fmt"
)


type Prompter struct {
    context LLMContext
}

func NewPrompter(context LLMContext) *Prompter {
    return &Prompter{context: context}
}


func (p *Prompter) GenerateCreatePrompt(description string, command Command) {
    messages := []Message{}
    messages = append(messages, Message {
        Role: "system",
        Content: p.context.PrompterPrompt,
    })

    userDescription := "type = Create, describes = " + description  + ", path = " + command.Path


    messages = append(messages, Message {
        Role: "user",
        Content: userDescription,
    })

    chatResponse := MakeChatRequest(p.context.ClassifierModelName,messages)
    content := chatResponse.Message.Content
    fmt.Println(content)

}
