package llm

import (
    "net/http"
    "bytes"
    "io"
    "encoding/json"
    "fmt"
)


type Message struct {
    Role string `json:"role"`
    Content string `json:"content"`
}

func (m Message) Show() {
    fmt.Println("Role : ", m.Role)
    fmt.Println("Content: ", m.Content)
}

type Chat struct {
    messages []Message
    context LLMContext
}


type ChatRequest struct {
    ModelName string `json:"model"`
    Messages []Message `json:"messages"`
    Stream bool `json:"stream"`
}

func NewChatRequest(
    modelName string,
    messages []Message,
    stream bool) *ChatRequest  {
    return &ChatRequest{
        ModelName: modelName,
        Messages: messages,
        Stream: stream,
    }

}

type ChatResponse struct {
    Message Message `json:"message"`
}


type Command struct {
    Type string `json:"type"`
    Path string `json:"path"`
}
func NewChat(context LLMContext) *Chat {
    messages := []Message{}
    messages = append(messages, Message {
        Role: "system",
        Content: context.ClassifierPrompt,
    })

    return &Chat{context: context, messages: messages}
}


func (c *Chat) Run(messageString string) Command {
    message := Message {
        Role: "user",
        Content: messageString,
    }

    c.messages = append(c.messages, message)
    reqData := NewChatRequest(
        c.context.ClassifierModelName,
        c.messages,
        false,
    )
    jsonData, err := json.Marshal(reqData)

    if err != nil {
        fmt.Println("Error converting request data for llm chat")
        panic(err)
    }

    resp, err := http.Post(
        "http://localhost:11434/api/chat",
        "application/json",
        bytes.NewBuffer(jsonData),
    )

    if err != nil {
        fmt.Println("Error making post request in llm chat")
        panic(err)
    }

    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)


    if err != nil {
        fmt.Println("Error reading the body response llm")
        panic(err)
    }


    var chatResponse ChatResponse
    err = json.Unmarshal(body, &chatResponse)

    if err != nil {
        fmt.Println("Error converting the body response llm")
        panic(err)
    }

    content := chatResponse.Message.Content

    fmt.Println(content)

    var command Command
    err = json.Unmarshal([]byte(content), &command)

    if err != nil {
        fmt.Println("Error converting the command")
        panic(err)
    }


    return command
}

func MakeChatRequest(modelName string, messages []Message) ChatResponse  {
    reqData := NewChatRequest(
        modelName,
        messages,
        false,
    )
    jsonData, err := json.Marshal(reqData)

    if err != nil {
        fmt.Println("Error converting request data for llm chat")
        panic(err)
    }

    resp, err := http.Post(
        "http://localhost:11434/api/chat",
        "application/json",
        bytes.NewBuffer(jsonData),
    )

    if err != nil {
        fmt.Println("Error making post request in llm chat")
        panic(err)
    }

    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)


    if err != nil {
        fmt.Println("Error reading the body response llm")
        panic(err)
    }


    var chatResponse ChatResponse
    err = json.Unmarshal(body, &chatResponse)

    if err != nil {
        fmt.Println("Error converting the body response llm")
        panic(err)
    }

    return chatResponse

}

