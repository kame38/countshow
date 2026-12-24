package main

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"strings"
)

//go:embed LICENSE
var licenseText string

func tr(en, ja string) string {
	for _, key := range []string{"COUNTSHOW_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(key); v != "" {
			if strings.HasPrefix(strings.ToLower(v), "ja") {
				return ja
			}
			break
		}
	}
	return en
}

type option struct {
	name, value, en, ja, example string
}

var options = []option{
	{"newyear", "", "Jan 1   Fireworks", "1月1日    花火", "--newyear -s"},
	{"valentine", "", "Feb 14  Floating hearts", "2月14日   ハート", "--valentine --demo"},
	{"halloween", "", "Oct 31  Pumpkin and bats", "10月31日  カボチャとコウモリ", "--halloween --demo"},
	{"christmas", "", "Dec 25  Tree and snow", "12月25日  ツリーと雪", "--christmas --demo"},
	{"birthday", "MM-DD", "Cake and balloons", "誕生日のケーキと風船", "--birthday 07-15 --demo"},
	{"demo", "", "Preview after 5 seconds", "5秒後に演出を試す", "--demo"},
	{"in", "DURATION", "Delay (30s, 2m, 1h or 0 for now)", "待ち時間を指定（30s、2m、1h、0 で即時）", "--in 30s"},
	{"at", "RFC3339", "Date and time including time zone", "タイムゾーン付きの日時を指定", "--at 2030-01-01T00:00:00+09:00"},
	{"s", "", "Stay silent until the event", "イベント時刻まで何も表示しない", "--newyear -s"},
	{"length", "DURATION", "Animation duration (default 12s)", "演出の長さ（標準 12s）", "--demo --length 20s"},
	{"plain", "", "Print text without animation", "文字のみで表示", "--in 30s --plain"},
	{"help", "", "Show help or look up an option", "一覧または個別の使い方を表示", "help birthday"},
	{"version", "", "Print version", "バージョンを表示", "--version"},
	{"license", "", "Print MIT license", "MITライセンスを表示", "--license"},
}

func (o option) flag() string {
	if o.name == "s" {
		return "-s"
	}
	return "--" + o.name
}

func (o option) line(w io.Writer) {
	label := o.flag()
	if o.name == "help" {
		label = "-h, --help"
	}
	fmt.Fprintf(w, "  %-20s %s\n", strings.TrimSpace(label+" "+o.value), tr(o.en, o.ja))
}

func usage(w io.Writer) {
	fmt.Fprintln(w, tr("Try it now", "今すぐ試す"), "  countshow --demo")
	fmt.Fprintln(w, "countshow [EVENT] [--demo | --in DURATION | --at RFC3339] [-s]")
	for _, o := range options {
		switch o.name {
		case "newyear":
			fmt.Fprintln(w, tr("\nEvents (next local midnight on the selected date)", "\nイベント（指定日の次の午前0時、現地時間）"))
		case "demo":
			fmt.Fprintln(w, tr("\nOverride event time (choose one)", "\n開始時刻の変更（いずれか一つ）"))
		case "s":
			fmt.Fprintln(w, tr("\nOptions", "\nオプション"))
		}
		o.line(w)
	}
	fmt.Fprintln(w, "\n  countshow --newyear -s\n  countshow --birthday 07-15 --demo\n  countshow help christmas")
}

func topic(w io.Writer, name string) error {
	for _, o := range options {
		if name == o.name {
			o.line(w)
			fmt.Fprintln(w, "  countshow "+o.example)
			return nil
		}
	}
	return unknown(name)
}

// Adjacent transpositions, insertions, deletions and substitutions each cost one.
func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	var older []int
	for i := 1; i <= len(a); i++ {
		row := make([]int, len(b)+1)
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			row[j] = min(prev[j]+1, row[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				row[j] = min(row[j], older[j-2]+1)
			}
		}
		older, prev = prev, row
	}
	return prev[len(b)]
}

func unknown(raw string) error {
	name, _, _ := strings.Cut(strings.TrimLeft(raw, "-"), "=")
	name = strings.ToLower(name)
	msg := fmt.Sprintf(tr("Unknown option %q.", "不明なオプション %q。"), raw)
	best := 3
	var matches []string
	for _, o := range options {
		if len(name) > len(o.name)+2 || name == "" {
			continue
		}
		score := distance(name, o.name)
		if len(name) >= 2 && strings.HasPrefix(o.name, name) {
			score = min(score, 1)
		}
		if score > min(2, len(name)/2) || score > best {
			continue
		}
		if score < best {
			best = score
			matches = nil
		}
		matches = append(matches, o.flag())
	}
	if len(matches) > 0 {
		msg += fmt.Sprintf(tr(" Did you mean %s?", " もしかして %s ですか？"), strings.Join(matches, ", "))
	}
	return fmt.Errorf("%s", msg)
}
