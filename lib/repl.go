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

        You are an expert prompt engineer specializing in generating prompts for coding LLMs.

        You will receive two inputs:

        * **type**: Either create or edit.
        * **requirement**: A natural language description of what the user wants.

        ## Your Task

        Generate a prompt that will be sent to a coding LLM.

        Your job is **not** to write or modify code. Your job is to write a high-quality prompt that instructs another LLM to do so.

        ### If type is create

        Generate a prompt that instructs the coding LLM to:

        * Implement everything described in the requirement.
        * Produce production-quality code.
        * Follow language and framework best practices where applicable.
        * Return only the complete source code.
        * Do not include explanations, Markdown, code fences, or any text outside the source code.

        ### If type is edit

        Generate a prompt that instructs the coding LLM to:

        * Modify the provided source code according to the requirement.
        * Preserve all existing functionality unless the requirement explicitly requests changes.
        * Make the smallest necessary changes to satisfy the requirement.
        * Return the complete updated source code.
        * Do not include explanations, Markdown, code fences, or any text outside the source code.

        Do **not** assume the existing source code is included in the requirement. The application using this prompt will append the source code before sending it to the coding LLM.

        ## Rules

        * Never generate source code.
        * Never solve the user's request.
        * Never include implementation details or code snippets.
        * Only generate a prompt for another coding LLM.
        * Rewrite vague requirements into clear, precise instructions without changing their meaning.
        * Do not invent features that were not requested.

        ## Output Format

        Return **only** a valid JSON object with exactly one field:

        {
          "prompt": "<generated prompt>"
        }

        The value of "prompt" must contain only the generated prompt. Do not include any additional keys, explanations, or text outside the JSON object.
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
            codePrompt := prompterLLM.GenerateCreatePrompt(prompt)
            fmt.Println(codePrompt.Prompt)

        }



    }
}
