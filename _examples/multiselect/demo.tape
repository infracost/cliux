# Run from the repo root: vhs _examples/multiselect/demo.tape
Output docs/media/multiselect.gif

Set Shell "bash"
Set FontSize 16
Set Width 1000
Set Height 600
Set Padding 20
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms
Env INFRACOST_TERMINAL_BACKGROUND "dark"

Hide
Type "go build -o /dev/null ./_examples/multiselect && clear"
Enter
Wait@60s
Show

Type "go run ./_examples/multiselect"
Enter
Sleep 1.5s
Down
Sleep 500ms
Space
Sleep 500ms
Down
Sleep 500ms
Space
Sleep 800ms
Enter
Sleep 2s
