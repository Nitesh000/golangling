// go_compat: Don't break your users (one possible solution)

package gocompat

// Get does the work. The tests replace it.
var Get = func(url string) (string, error) { return "", nil }

// Logger receives messages.
type Logger interface {
	Log(msg string)
}

// RetryLogger can be implemented by a Logger that wants to know about retries.
type RetryLogger interface {
	LogRetry(url string)
}

type settings struct {
	retries int
	logger  Logger
}

// Option changes how FetchWith works.
type Option func(*settings)

// Retries sets how often a failed request is repeated.
func Retries(n int) Option { return func(s *settings) { s.retries = n } }

// WithLogger sets a logger. If it is a RetryLogger too, it hears about retries.
func WithLogger(l Logger) Option { return func(s *settings) { s.logger = l } }

// Fetch loads a page.
//
// Deprecated: use FetchWith, which can do more.
func Fetch(url string) (string, error) { return FetchWith(url) }

// FetchWith loads a page.
func FetchWith(url string, opts ...Option) (string, error) {
	var s settings
	for _, o := range opts {
		o(&s)
	}
	body, err := Get(url)
	for ; err != nil && s.retries > 0; s.retries-- {
		if r, ok := s.logger.(RetryLogger); ok {
			r.LogRetry(url)
		}
		body, err = Get(url)
	}
	if err != nil && s.logger != nil {
		s.logger.Log("failed: " + url)
	}
	return body, err
}
