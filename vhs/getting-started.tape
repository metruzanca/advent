# Getting-started demo: init, new, run, save, and the assertion on rerun.
#
# Regenerate from the repo root:
#   vhs vhs/getting-started.tape
#
# Needs `advent` on PATH plus the Go toolchain. The hidden setup seeds a
# solved 2015 day 1 solution and a short input so the recording does not spend
# screentime in an editor; the scaffold, run, save, and assert steps are the
# real workflow.

Require advent
Require go

Output docs/gifs/getting-started.gif

Set Shell "bash"
Set FontFamily "FiraCode Nerd Font"
Set FontSize 20
Set Width 1200
Set Height 640
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 45ms
Set Framerate 15
Set CursorBlink false

Hide
Type "export PS1='$ '"
Enter
Type "demo=$PWD"
Enter
Type "rm -rf /tmp/advent-getting-started && mkdir -p /tmp/advent-getting-started/go/aoc2015/day01 /tmp/advent-getting-started/inputs/2015 && cd /tmp/advent-getting-started"
Enter
Type "cp $demo/vhs/demo/2015-01.go.txt go/aoc2015/day01/solution.go"
Enter
Type "cp $demo/vhs/demo/2015-01.txt inputs/2015/01.txt"
Enter
Type "clear"
Enter
Sleep 500ms
Show

Type "advent init go"
Enter
Sleep 2s
Enter
Sleep 1s

Type "advent new --year 2015 --day 1"
Enter
Sleep 2s

Type "advent run --year 2015 --day 1"
Enter
Sleep 2s

Type "advent run --year 2015 --day 1 --save"
Enter
Sleep 2s

Type "advent run --year 2015 --day 1"
Enter
Sleep 3s
