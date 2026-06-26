package llm

import (
    "fmt"
    "encoding/json"
)

type Coder struct {
    context LLMContext
}

type GeneratedCode struct {
    Code string `json:"code"`
    Description string `json:"description"`
}

func NewCoder(context LLMContext) *Coder {
    return &Coder{context: context}
}

func (c *Coder) GenerateCode(codePrompt CodePrompt) GeneratedCode {

    messages := []Message{}
    messages = append(messages, Message {
        Role: "system",
        Content: c.context.CoderPrompt,
    })

    prompt := codePrompt.Prompt



    messages = append(messages, Message {
        Role: "user",
        Content: "CodePrompt: " + prompt,
    })

    chatResponse := MakeChatRequest(c.context.PrompterModelName,messages)
    content := chatResponse.Message.Content
    contentClearer := NewContentClearer()
    content = contentClearer.Clean(content)

    var generatedCode GeneratedCode
    err := json.Unmarshal([]byte(content), &generatedCode)

    if err != nil {
        fmt.Println("Error converting the codePrompt")
        panic(err)
    }

    return generatedCode

}


