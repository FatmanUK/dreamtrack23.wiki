package main

import (
	"os"
	"time"
)

type _loglevel int32

const (
	ERROR = _loglevel(0)
	WARN  = _loglevel(1)
	INFO  = _loglevel(2)
	DEBUG = _loglevel(3)
)

var prefixes = [4]string {"[OwO]", "[o.O]", "[o.o]", "[-.-]"}

const timeFmt = "2006-01-02 15:04:05.000000 UTC "

type Log struct {
	loglevel _loglevel
	HasTime bool
	HasPrefix bool
}

func (re Log) log(i _loglevel, s string) {
	if re.loglevel >= i {
		if re.HasTime {
			ts := time.Now().UTC().Format(timeFmt)
			os.Stderr.WriteString(ts)
		}
		if re.HasPrefix {
			os.Stderr.WriteString(prefixes[i] + " ")
		}
		os.Stderr.WriteString(s + "\n")
		os.Stderr.Sync()
	}
}
