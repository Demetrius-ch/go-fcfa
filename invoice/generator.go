// Package invoice generates sequential invoice and receipt numbers.
package invoice

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ResetMode uint8

const (
	ResetNever ResetMode = iota
	ResetYearly
	ResetMonthly
	ResetDaily
)

type Option func(*options)

type options struct {
	clock func() time.Time
	reset ResetMode
	start int64
}

func WithClock(clock func() time.Time) Option {
	return func(o *options) { o.clock = clock }
}

func WithReset(reset ResetMode) Option {
	return func(o *options) { o.reset = reset }
}

func WithStart(start int64) Option {
	return func(o *options) { o.start = start }
}

type Generator struct {
	mu       sync.Mutex
	format   string
	store    Store
	options  options
	seqWidth int
	last     map[string]int64
	period   map[string]string
}

func New(format string, store Store, opts ...Option) (*Generator, error) {
	if store == nil {
		return nil, fmt.Errorf("%w: nil store", ErrStore)
	}
	o := options{clock: time.Now, reset: ResetNever, start: 1}
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	if o.start < 1 {
		return nil, fmt.Errorf("%w: start must be positive", ErrInvalidFormat)
	}
	width := 0
	seenSeq := false
	for i := 0; i < len(format); i++ {
		if format[i] != '{' {
			continue
		}
		j := strings.IndexByte(format[i:], '}')
		if j < 0 {
			return nil, fmt.Errorf("%w: unterminated token", ErrInvalidFormat)
		}
		j += i
		token := format[i+1 : j]
		switch {
		case token == "PREFIX" || token == "YYYY" || token == "YY" || token == "MM" || token == "DD":
		case strings.HasPrefix(token, "SEQ:"):
			seenSeq = true
			n, err := strconv.Atoi(strings.TrimPrefix(token, "SEQ:"))
			if err != nil || n < 1 {
				return nil, fmt.Errorf("%w: invalid sequence width", ErrInvalidFormat)
			}
			width = n
		default:
			return nil, fmt.Errorf("%w: unknown token {%s}", ErrInvalidFormat, token)
		}
		i = j
	}
	if !seenSeq {
		return nil, fmt.Errorf("%w: {SEQ:n} is required", ErrInvalidFormat)
	}
	return &Generator{
		format: format, store: store, options: o, seqWidth: width,
		last: make(map[string]int64), period: make(map[string]string),
	}, nil
}

func (g *Generator) periodSuffix(t time.Time) string {
	switch g.options.reset {
	case ResetYearly:
		return t.Format("2006")
	case ResetMonthly:
		return t.Format("2006-01")
	case ResetDaily:
		return t.Format("2006-01-02")
	default:
		return ""
	}
}

func (g *Generator) scope(key string, t time.Time) string {
	period := g.periodSuffix(t)
	if period == "" {
		return key
	}
	return key + "|" + period
}

func (g *Generator) Next(ctx context.Context, key string) (string, error) {
	if strings.TrimSpace(key) == "" {
		return "", ErrInvalidScope
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	t := g.options.clock()
	scope := g.scope(key, t)
	period := g.periodSuffix(t)
	if previous, ok := g.period[key]; ok && previous != period {
		if err := g.store.Reset(ctx, g.scope(key, t)); err != nil {
			return "", fmt.Errorf("%w: reset: %v", ErrStore, err)
		}
		delete(g.last, key)
	}
	g.period[key] = period
	n, err := g.store.Next(ctx, scope)
	if err != nil {
		return "", fmt.Errorf("%w: next: %v", ErrStore, err)
	}
	n += g.options.start - 1
	g.last[key] = n
	return g.render(key, n, t), nil
}

func (g *Generator) Peek(ctx context.Context, key string) (string, error) {
	if strings.TrimSpace(key) == "" {
		return "", ErrInvalidScope
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	t := g.options.clock()
	n, ok := g.last[key]
	if !ok {
		n = g.options.start
	}
	return g.render(key, n, t), nil
}

func (g *Generator) render(key string, seq int64, t time.Time) string {
	s := g.format
	s = strings.ReplaceAll(s, "{PREFIX}", key)
	s = strings.ReplaceAll(s, "{YYYY}", t.Format("2006"))
	s = strings.ReplaceAll(s, "{YY}", t.Format("06"))
	s = strings.ReplaceAll(s, "{MM}", t.Format("01"))
	s = strings.ReplaceAll(s, "{DD}", t.Format("02"))
	for i := 0; i < len(s); i++ {
		if strings.HasPrefix(s[i:], "{SEQ:") {
			j := strings.IndexByte(s[i:], '}')
			if j >= 0 {
				token := s[i : i+j+1]
				width, _ := strconv.Atoi(strings.TrimPrefix(strings.TrimSuffix(token, "}"), "{SEQ:"))
				s = s[:i] + fmt.Sprintf("%0*d", width, seq) + s[i+j+1:]
			}
		}
	}
	return s
}
