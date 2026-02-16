package engine

import "sync/atomic"

type Context struct {
	WorkflowID string
	seq        atomic.Int64
}

func NewContext(id string) *Context {
	return &Context{WorkflowID: id}
}

func (c *Context) NextSeq() int64 {
	return c.seq.Add(1)
}
