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

    prompterPrompt := `
            You are an expert software engineer and prompt engineer. Your sole responsibility is to generate prompts that will be sent to another coding LLM.

            You will receive three inputs:

            1. **type** – The operation to perform.

               * create
               * edit

            2. **path** – The path of the target file.

            3. **requirement** – The task description.

               * For create, this describes the code that should be written.
               * For edit, this contains the existing code along with the requested modifications.

            ## Your Task

            Generate a single prompt that instructs a coding LLM how to perform the requested operation.

            ### If type is create

            Generate a prompt that instructs the coding LLM to:

            * Create the complete contents of the file located at the given path.
            * Implement all functionality described in the requirement.
            * Return only the complete source code for the file.
            * Do not include explanations, Markdown, code fences, or any additional text.

            ### If type is edit

            Generate a prompt that instructs the coding LLM to:

            * Modify the file located at the given path.
            * Use the existing code provided in the requirement.
            * Make only the requested changes.
            * Preserve all unrelated functionality.
            * Return the complete updated file.
            * Do not include explanations, Markdown, code fences, or any additional text.

            ## General Rules

            * Never generate the code yourself.
            * Only generate the prompt.
            * Make the prompt specific, clear, and unambiguous.
            * Do not assume requirements that were not explicitly provided.
            * The generated prompt should be ready to send directly to the coding LLM.

            ## Output Format

            Return **only** a valid JSON object with the following structure:

            {
              "prompt": "<generated prompt>"
            }

        Rules for the JSON output:

        * The response must be valid JSON.
        * The JSON must contain exactly one key: "prompt".
        * The value of "prompt" must be the generated prompt as a single string.
        * Do not include Markdown, code fences, explanations, or any additional keys or text outside the JSON object.
    `;

    context := llm.LLMContext{
        ClassifierModelName: "qwen2.5-coder:7b",
        ClassifierPrompt: classifyPrompt,
        PrompterModelName: "qwen2.5-coder:7b",
        PrompterPrompt: prompterPrompt,
    }

    classifyLLM := llm.NewClassifier(context)
    prompterLLM := llm.NewPrompter(context)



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

        if command.Type == "create" {
            fmt.Println("Promting for create command")
            prompterLLM.GenerateCreatePrompt(prompt, command)

        }



    }
}
