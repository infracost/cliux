# Run from the repo root: vhs _examples/confirm/demo.tape
Output docs/media/confirm.gif

Set Shell "bash"
Set FontSize 16
Set Width 1000
Set Height 600
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms
Env INFRACOST_TERMINAL_BACKGROUND "dark"

Hide
Type "go build -o /dev/null ./_examples/confirm && clear"
Enter
Wait@60s
Show

Type "go run ./_examples/confirm"
Enter
Sleep 1.5s
Tab
Sleep 800ms
Enter
Sleep 2s
