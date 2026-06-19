package lib

import (
    "fmt"
    "bufio"
    "os"
)

type Repl struct {
}

func NewRepl() *Repl {
    return &Repl {}
}

func (r *Repl)Start() {
    fmt.Println("Welcome to go claude")
    scanner := bufio.NewScanner(os.Stdin)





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

        fmt.Println(prompt)


    }
}
