package main

import (
	"context"
	"slices"
)

// A check is one step of verify.
type check struct {
	name string
	do   func(ctx context.Context, e *env) error
}

// verify runs every check in order, says the result of each, and stops at the
// first failure. The last line it prints is the verdict.
func verify(ctx context.Context, e *env, fast bool) bool {
	start := e.now()
	list := checks(fast)
	for _, c := range list {
		err := c.do(ctx, e)
		if ctx.Err() != nil {
			e.out.line(msgVerifyCancelled(c.name))
			return false
		}
		if err != nil {
			sayFailed(e, c.name, err)
			e.out.line(msgVerifyStopped(c.name))
			return false
		}
		e.out.line(msgPassed(c.name))
	}
	e.out.line(msgVerifyPassed(len(list), e.now().Sub(start), fast))
	return true
}

// checks lists verify's steps. They follow docs/research/go-toolchain.md, with
// the differences recorded in decision 0007. The fast list leaves out the slow
// race detector, dead code and vulnerability checks.
func checks(fast bool) []check {
	list := []check{
		{"pinned tools", ensureTools},
		{"module files", checkModules},
		{"lint configuration", runTool(lintTool, "config", "verify")},
		{"formatting", runTool(lintTool, "fmt", "--diff", "./...")},
		{"lint for " + speakList(allSystems()), lintEachSystem},
		{"builds for " + speakList(slices.Concat(buildTargets, serverTargets)), buildEachTarget},
	}
	if fast {
		return append(list,
			check{"tests", runTests(false)},
			check{"coverage", checkCoverage})
	}
	return append(list,
		check{"tests with the race detector", runTests(true)},
		check{"coverage", checkCoverage},
		check{"dead code", checkDeadCode},
		check{"vulnerabilities", runTool(vulnTool, "./...")})
}
