package main

import (
	"os/exec"
	"syscall"
)

func init() { hide = func(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} } }
