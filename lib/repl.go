package lib

import (
    "fmt"
    "bufio"
    "os"
    "musa.io/claude_go/llm"
)

type Repl struct {
}

func NewRepl() *Repl {
    return &Repl {}
}

func (r *Repl)Start() {
    fmt.Println("Welcome to go claude")
    scanner := bufio.NewScanner(os.Stdin)
    classifyPrompt := `
        You classify a user's file request into exactly one operation.
        Respond with JSON only: {"path": "<file path mentioned or implied>", "type": "<create|edit|delete>"}.

        Rules:
        - Asking to make a brand new file -> create
        - Asking to change/fix/update/rename/add to an EXISTING file -> edit
        - Asking to remove/delete a file -> delete

        Output nothing except the JSON object. No explanations. Ex:
        User : Create a main.py that print hello worlld
        {
            "type" : "create",
            "path" : "./main.py"
        }

    `;

    context := llm.LLMContext{
        ClassifierModelName: "qwen2.5-coder:7b",
        ClassifierPrompt: classifyPrompt,
    }

    classifyLLM := llm.NewClassifier(context)



    running := true 

    for running {
        fmt.Print(">> ")
        prompt := ""

        if scanner.Scan() {
            prompt =  scanner.Text()
        }

        if prompt == "exit" {
            running = false
        }

        command := classifyLLM.Run(prompt)

        fmt.Println(command)


    }
}
