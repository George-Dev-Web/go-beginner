# AI Prompt Journal

Prompt 1: Discovery & Strategy
Prompt used: "I am a software development student. I need to choose a language that isn't Python, Java, or JavaScript for a capstone project. What is a high-demand language for backend engineering that is easy to set up for a beginner?"

AI’s Response Summary: The AI recommended Go (Golang), citing its simple syntax, fast build times, and strong presence in modern DevOps.

Reflection: This prompt helped me bypass the "analysis paralysis" of choosing a language. The AI identified that Go's lack of complex OOP features like classes would help me finish a project quickly.

Prompt 2: Implementation Details
Prompt used: "Give me a step-by-step guide to initialize a Go module and write a simple web server that listens on port 8080. Explain the 'net/http' package."

AI’s Response Summary: It provided the go mod init command and a concise code snippet using the standard library.

Reflection: The AI acted as a technical lead, explaining that Go's standard library is powerful enough to build a server without needing external frameworks (like Express or Flask). This reduced the complexity of my project.

Prompt 3: Troubleshooting
Prompt used: "When I try to compile, I get the error: 'imported and not used: fmt'. Why does Go do this and how do I fix it?"

AI’s Response Summary: The AI explained Go's design philosophy regarding unused code and instructed me to remove the import if the package isn't being called.

Reflection: This was a critical learning moment. I learned that Go enforces clean code at the compiler level, which is a significant difference from languages I've used before.

## Common Issues & Fixes

Issue: main.go:3:8: no required module provides package...

Fix: Ensure go mod init was run in the current directory to create the go.mod file.

Issue: Address already in use.

Fix: A previous instance of the server is still running. Use Ctrl+C in the terminal to stop it, or change the port to :9000.

## References

Official Go Documentation
Go by Example
A Tour of Go
