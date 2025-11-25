# Shopping list in GO
A simple project i made to learn the basics of Go. The project is a TUI (Text User Interface)

Uses a module called [Bubbletea](https://github.com/charmbracelet/bubbletea)

### Prerequisites
- Installed Go

### Usage:
1. Clone the project
```bash
git clone https://github.com/Denotess/simple-go-shopping-list-tui
```
2. Install the modules used in the project
```go
go mod tidy
```
3. Run the project
```go
go run .
```

### How to use
- Use the arrow keys to navigate through the TUI
- Press "i" to enter edit mode, press enter to exit when done typing
- Press *ctrl + c* or *q* to exit

![A screenshot of the app](screenshot.png)
**Features**:
- marking completed tasks
- inserting your own tasks

## Ideas
- Make data persistent
- Edit existing tasks


