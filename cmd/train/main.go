package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

type options struct {
	python  string
	script  string
	cwd     string
	dryRun  bool
	prefix  bool
	timeout time.Duration
}

func main() {
	var opt options
	flag.StringVar(&opt.python, "python", "", "")
	flag.StringVar(&opt.script, "script", "train/train.py", "")
	flag.StringVar(&opt.cwd, "cwd", "", "")
	flag.BoolVar(&opt.dryRun, "dry-run", false, "")
	flag.BoolVar(&opt.prefix, "prefix", true, "")
	flag.DurationVar(&opt.timeout, "timeout", 0, "")
	flag.Parse()

	passArgs := flag.Args()

	if opt.cwd == "" {
		if wd, err := os.Getwd(); err == nil {
			opt.cwd = wd
		}
	}
	opt.script = filepath.Clean(opt.script)

	py := opt.python
	if py == "" {
		py = "python"
		if _, err := exec.LookPath(py); err != nil {
			py = "py"
		}
	}

	argv := make([]string, 0, 4+len(passArgs))
	argv = append(argv, py)
	if py == "py" {
		argv = append(argv, "-3")
	}
	argv = append(argv, opt.script)
	argv = append(argv, passArgs...)

	if opt.dryRun {
		fmt.Println(joinCmd(argv))
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if opt.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opt.timeout)
		defer cancel()
	}

	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = opt.cwd

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}

	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		pumpLines(os.Stdout, stdout, opt.prefix, "[train] ")
	}()
	go func() {
		defer wg.Done()
		pumpLines(os.Stderr, stderr, opt.prefix, "[train:err] ")
	}()

	waitErr := cmd.Wait()
	wg.Wait()
	if waitErr != nil {
		if ctx.Err() == context.DeadlineExceeded {
			fmt.Fprintln(os.Stderr, "timeout")
			os.Exit(124)
		}
		if exitErr, ok := waitErr.(*exec.ExitError); ok {
			if st, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				os.Exit(st.ExitStatus())
			}
		}
		fmt.Fprintln(os.Stderr, waitErr.Error())
		os.Exit(1)
	}
}

func pumpLines(dst io.Writer, r io.Reader, prefix bool, p string) {
	sc := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if prefix {
			fmt.Fprintln(dst, p+line)
		} else {
			fmt.Fprintln(dst, line)
		}
	}
}

func joinCmd(argv []string) string {
	out := ""
	for i, s := range argv {
		if i > 0 {
			out += " "
		}
		if needsQuote(s) {
			out += `"` + s + `"`
		} else {
			out += s
		}
	}
	return out
}

func needsQuote(s string) bool {
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '"' {
			return true
		}
	}
	return false
}

