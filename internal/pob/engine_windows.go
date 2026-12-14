//go:build windows

package pob

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
)

// RunEngine is the app's child process mode (-pob-engine): Path of Building
// from dir (the folder with src and runtime) in LuaJIT, one JSON request per
// line on stdin, one answer per line on stdout, marked, since PoB may print
// too. It returns when stdin closes (the app stopped it or quit); the result
// is the exit code.
func RunEngine(dir string) int {
	runtime.LockOSThread() // every Lua call on one thread
	if err := runEngine(dir); err != nil {
		fmt.Fprintln(os.Stderr, "bridge: engine:", err)
		return 1
	}
	return 0
}

func runEngine(dir string) error {
	rt := filepath.Join(dir, "runtime")
	setDllDirectory(rt)
	if err := os.Chdir(filepath.Join(dir, "src")); err != nil {
		return err
	}
	l, err := openLua(filepath.Join(rt, "lua51.dll"))
	if err != nil {
		return err
	}
	boot := `package.path = "../runtime/lua/?.lua;../runtime/lua/?/init.lua;" .. package.path
package.cpath = "../runtime/?.dll;" .. package.cpath
arg = {} -- the lua interpreter's command-line table; PoB reads it`
	if err := l.Run("boot", boot); err != nil {
		return err
	}
	if err := l.Run("bridge", bridgeLua); err != nil {
		return err
	}
	out := bufio.NewWriter(os.Stdout)
	call := func(req string) {
		res, err := l.Call("__bridge", req)
		if err != nil {
			b, _ := json.Marshal(map[string]string{"error": err.Error()})
			res = string(b)
		}
		out.WriteString(answerMark)
		out.WriteString(res)
		out.WriteByte('\n')
		out.Flush()
	}
	call(`{"op":"init"}`)
	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 1<<20), 64<<20)
	for in.Scan() {
		call(in.Text())
	}
	return in.Err()
}

// hideConsole keeps a console window from opening for the engine when the
// parent has one (tests); the app itself has none.
func hideConsole(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
