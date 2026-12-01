# Browse demo: filter by topic and solve time, inspect one puzzle, find
# lookalikes, then use the interactive picker.
#
# Regenerate from the repo root:
#   vhs vhs/browse.tape
#
# Needs `advent` on PATH. Browse needs no project and no network.

Require advent

Output docs/gifs/browse.gif

Set Shell "bash"
Set FontFamily "FiraCode Nerd Font"
Set FontSize 16
Set Width 1200
Set Height 620
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 40ms
Set Framerate 15
Set CursorBlink false

Hide
Type "export PS1='$ '"
Enter
Type "rm -rf /tmp/advent-browse-demo && mkdir -p /tmp/advent-browse-demo && cd /tmp/advent-browse-demo && clear"
Enter
Sleep 500ms
Show

Type "advent browse --category grids --max-lead 5m --limit 6"
Enter
Sleep 2s

Type "advent browse show 2019/14"
Enter
Sleep 2s

Type "advent browse similar 2019/14"
Enter
Sleep 3s

Type "advent browse"
Enter
Sleep 2s
Down 7
Sleep 500ms
Space
Sleep 1500ms
Enter
Sleep 1500ms
Enter
Sleep 3s
