//go:build !unix

package main

import "os/exec"

func killGroup(cmd *exec.Cmd) {}
