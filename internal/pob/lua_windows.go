//go:build windows

package pob

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

// Minimal binding to LuaJIT's lua51.dll (the runtime Path of Building ships),
// called without cgo. Only what the engine needs: run a chunk, call a global
// function with one string argument and read its string result.

const luaGlobalsIndex = -10002 // LUA_GLOBALSINDEX in Lua 5.1 / LuaJIT

type Lua struct {
	L                                                         uintptr
	pcall, getfield, pushlstring, tolstring, settop, loadbuff *syscall.Proc
}

func openLua(dllPath string) (*Lua, error) {
	dll, err := syscall.LoadDLL(dllPath)
	if err != nil {
		return nil, fmt.Errorf("loading %s: %w", dllPath, err)
	}
	var missing error
	find := func(name string) *syscall.Proc {
		p, e := dll.FindProc(name)
		if e != nil && missing == nil {
			missing = fmt.Errorf("%s: %w", name, e)
		}
		return p
	}
	newState, openLibs := find("luaL_newstate"), find("luaL_openlibs")
	l := &Lua{
		pcall: find("lua_pcall"), getfield: find("lua_getfield"), pushlstring: find("lua_pushlstring"),
		tolstring: find("lua_tolstring"), settop: find("lua_settop"), loadbuff: find("luaL_loadbuffer"),
	}
	if missing != nil {
		return nil, missing
	}
	L, _, _ := newState.Call()
	if L == 0 {
		return nil, errors.New("luaL_newstate failed")
	}
	openLibs.Call(L)
	l.L = L
	return l, nil
}

func cString(s string) []byte { return append([]byte(s), 0) }

func intArg(v int) uintptr { return uintptr(int64(v)) }

func (l *Lua) str(idx int) string {
	var n uintptr
	p, _, _ := l.tolstring.Call(l.L, intArg(idx), uintptr(unsafe.Pointer(&n)))
	if p == 0 {
		return ""
	}
	return string(unsafe.Slice((*byte)(unsafe.Pointer(p)), n)) //nolint:govet // memory owned by Lua, copied at once
}

func (l *Lua) pop() { l.settop.Call(l.L, intArg(-2)) }

// Run loads and runs a chunk of Lua source.
func (l *Lua) Run(name, code string) error {
	src := []byte(code)
	nm := cString("=" + name)
	r, _, _ := l.loadbuff.Call(l.L, uintptr(unsafe.Pointer(&src[0])), uintptr(len(src)), uintptr(unsafe.Pointer(&nm[0])))
	runtime.KeepAlive(src)
	runtime.KeepAlive(nm)
	if r != 0 {
		msg := l.str(-1)
		l.pop()
		return errors.New(msg)
	}
	r, _, _ = l.pcall.Call(l.L, 0, 0, 0)
	if r != 0 {
		msg := l.str(-1)
		l.pop()
		return errors.New(msg)
	}
	return nil
}

// Call calls the global function fn(arg) and returns its string result.
func (l *Lua) Call(fn, arg string) (string, error) {
	name := cString(fn)
	l.getfield.Call(l.L, intArg(luaGlobalsIndex), uintptr(unsafe.Pointer(&name[0])))
	a := []byte(arg)
	var p uintptr
	if len(a) > 0 {
		p = uintptr(unsafe.Pointer(&a[0]))
	}
	l.pushlstring.Call(l.L, p, uintptr(len(a)))
	runtime.KeepAlive(a)
	runtime.KeepAlive(name)
	r, _, _ := l.pcall.Call(l.L, 1, 1, 0)
	out := l.str(-1)
	l.pop()
	if r != 0 {
		return "", errors.New(out)
	}
	return out, nil
}

func setDllDirectory(dir string) {
	k := syscall.NewLazyDLL("kernel32.dll").NewProc("SetDllDirectoryW")
	p, err := syscall.UTF16PtrFromString(dir)
	if err == nil {
		k.Call(uintptr(unsafe.Pointer(p)))
	}
}
