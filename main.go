package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

)

func main() {
	flag.Usage = func() { fmt.Fprintf(os.Stderr, "promptfoo-lite — Run expected substring checks: expect|output lines\n") }
	flag.Parse()
	var in string
	if flag.NArg() > 0 { in = strings.Join(flag.Args(), " ") } else {
		b, err := io.ReadAll(os.Stdin)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		in = string(b)
	}
	out, err := Process(strings.TrimSpace(in))
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	fmt.Println(out)
}

func Process(in string) (string, error) {
	pass,fail:=0,0
	for _,line:=range strings.Split(in,"\n"){
		line=strings.TrimSpace(line); if line==""{continue}
		exp,out,_:=strings.Cut(line,"|")
		if strings.Contains(out, strings.TrimSpace(exp)){pass++} else {fail++}
	}
	return fmt.Sprintf("pass=%d fail=%d", pass, fail), nil
}
