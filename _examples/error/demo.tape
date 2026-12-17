# Run from the repo root: vhs _examples/error/demo.tape

Set Shell "bash"
Set FontSize 16
Set Width 1000
Set Height 600
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms
Env INFRACOST_TERMINAL_BACKGROUND "dark"

Hide
Type "go build -o /dev/null ./_examples/error && clear"
Enter
Wait@60s
Show

Type "go run ./_examples/error"
Enter
Wait
Sleep 500ms
Screenshot docs/media/error.png
