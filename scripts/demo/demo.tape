# The README's demo. Record it with scripts/demo.sh, which sets up the sample
# accounts; the output path comes from there.
Require ccam

Set Shell "bash"
Set FontSize 20
Set Width 1100
Set Height 540
Set Padding 24
Set Theme "GitHub Dark"
Set TypingSpeed 55ms
Set Framerate 20

Hide
Type "cd ~/code/acme && clear"
Enter
Sleep 500ms
Show

Type "ccam add work --shortcut ccwork"
Sleep 400ms
Enter
Sleep 3.5s

Type "ccwork"
Sleep 400ms
Enter
Sleep 2.2s

Type "ccam personal"
Sleep 400ms
Enter
Sleep 2.8s

Hide
Type "clear"
Enter
Sleep 200ms
Show
Type "ccam usage"
Sleep 400ms
Enter
Sleep 4.5s
