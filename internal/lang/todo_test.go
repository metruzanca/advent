package lang

import "testing"

func TestIsTodoOutput(t *testing.T) {
	cases := []struct {
		name string
		text string
		want bool
	}{
		{
			name: "go",
			text: "part 1 not implemented\n",
			want: true,
		},
		{
			name: "javascript",
			text: "Error: part 2 not implemented\n    at part2 (/tmp/day.js:4:9)\n",
			want: true,
		},
		{
			name: "python",
			text: "Traceback (most recent call last):\n  File \"day.py\", line 2, in <module>\n    part1(input)\nNotImplementedError: part 1\n",
			want: true,
		},
		{
			name: "csharp",
			text: "System.NotImplementedException: part 1\n   at Aoc2024.Day01.Part1(String input)\n",
			want: true,
		},
		{
			name: "scala",
			text: "scala.NotImplementedError: part 1\n\tat aoc2024.Day01$.part1(Day01.scala:4)\n",
			want: true,
		},
		{
			name: "gleam",
			text: "\x1b[31;1mruntime error\x1b[39m: todo\x1b[0m\n\n`todo` expression evaluated. This code has not yet been implemented.\n",
			want: true,
		},
		{
			name: "real error",
			text: "panic: index out of range [3] with length 3\n",
			want: false,
		},
		{
			name: "empty",
			text: "",
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsTodoOutput(tc.text); got != tc.want {
				t.Fatalf("IsTodoOutput(%q) = %v, want %v", tc.text, got, tc.want)
			}
		})
	}
}

func TestStripANSI(t *testing.T) {
	got := StripANSI("\x1b[31;1mruntime error\x1b[39m: todo\x1b[0m")
	if want := "runtime error: todo"; got != want {
		t.Fatalf("StripANSI() = %q, want %q", got, want)
	}
}
