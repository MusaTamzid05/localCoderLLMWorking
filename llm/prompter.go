package llm

import (
    "fmt"
    "encoding/json"
)


type Prompter struct {
    context LLMContext
}

type CodePrompt struct {
    Prompt string `json:"prompt"`
}

func NewPrompter(context LLMContext) *Prompter {
    return &Prompter{context: context}
}



func (p *Prompter) GenerateCreatePrompt(description string) CodePrompt  {
    messages := []Message{}
    messages = append(messages, Message {
        Role: "system",
        Content: p.context.PrompterPrompt,
    })

    userDescription := "type = Create, requirement = " + description


    messages = append(messages, Message {
        Role: "user",
        Content: userDescription,
    })

    chatResponse := MakeChatRequest(p.context.PrompterModelName,messages)
    content := chatResponse.Message.Content

    contentClearer := NewContentClearer()
    content = contentClearer.Clean(content)

    fmt.Println("prompter " + content)


    var codePrompt CodePrompt
    err := json.Unmarshal([]byte(content), &codePrompt)


    if err != nil {
        fmt.Println("Error converting the codePrompt")
        panic(err)
    }

    return codePrompt


}
