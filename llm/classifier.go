package llm

import (
    "fmt"
    "encoding/json"
    "strings"
)

type Classifier struct {
    context LLMContext
}

func NewClassifier(context LLMContext) *Classifier {
    return &Classifier{context: context}
}

func (c *Classifier) Run(messageString string) Command  {
    messages := []Message{}
    messages = append(messages, Message {
        Role: "system",
        Content: c.context.ClassifierPrompt,
    })


    messages = append(messages, Message {
        Role: "user",
        Content: messageString,
    })

    chatResponse := MakeChatRequest(c.context.ClassifierModelName,messages)
    content := chatResponse.Message.Content
    content = strings.ReplaceAll(content, "`", "")


    var command Command
    err := json.Unmarshal([]byte(content), &command)

    if err != nil {
        fmt.Println("Error converting the command")
        panic(err)
    }

    return command


}

