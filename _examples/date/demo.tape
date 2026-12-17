# Run from the repo root: vhs _examples/date/demo.tape
Output docs/media/date.gif

Set Shell "bash"
Set FontSize 16
Set Width 1000
Set Height 600
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms
Env INFRACOST_TERMINAL_BACKGROUND "dark"

Hide
Type "go build -o /dev/null ./_examples/date && clear"
Enter
Wait@60s
Show

Type "go run ./_examples/date"
Enter
Sleep 1.5s
Tab
Sleep 500ms
Right
Sleep 300ms
Right
Sleep 300ms
Down
Sleep 800ms
Enter
Sleep 2s
