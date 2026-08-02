package main

import (
	"os"
	"strings"
	"testing"
)

func init() { _ = os.DevNull; _ = strings.TrimSpace }

func TestProcess(t *testing.T){ out,_:=Process("foo|x foo y"); if out!="pass=1 fail=0"{t.Fatal(out)} }
