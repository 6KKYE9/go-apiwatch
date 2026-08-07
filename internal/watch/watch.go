package watch

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Result 表示一次检查的结果。
type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Error      string
	Time       time.Time
}

// Check 对一个 URL 做 GET 请求。
func Check(url string, timeout time.Duration) Result {
	r := Result{URL: url, Time: time.Now()}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Get(url)
	r.Duration = time.Since(r.Time)
	if err != nil {
		r.Error = err.Error()
		return r
	}
	defer resp.Body.Close()
	r.StatusCode = resp.StatusCode
	return r
}

// CheckAll 并发检查多个 URL。
func CheckAll(urls []string, timeout time.Duration) []Result {
	var wg sync.WaitGroup
	results := make([]Result, len(urls))
	for i, u := range urls {
		wg.Add(1)
		go func(idx int, url string) {
			defer wg.Done()
			results[idx] = Check(url, timeout)
		}(i, u)
	}
	wg.Wait()
	return results
}

// OK 判断结果是否正常（2xx 状态码）。
func (r Result) OK() bool {
	return r.StatusCode >= 200 && r.StatusCode < 300 && r.Error == ""
}

// Summary 汇总多个检查结果。
type Summary struct {
	Total   int
	OK      int
	Fail    int
	AvgTime time.Duration
	MaxTime time.Duration
	MinTime time.Duration
}

func Summarize(results []Result) Summary {
	s := Summary{Total: len(results)}
	if s.Total == 0 {
		return s
	}
	var totalDur time.Duration
	s.MinTime = 1<<63 - 1
	for _, r := range results {
		if r.OK() {
			s.OK++
		} else {
			s.Fail++
		}
		totalDur += r.Duration
		if r.Duration > s.MaxTime {
			s.MaxTime = r.Duration
		}
		if r.Duration < s.MinTime {
			s.MinTime = r.Duration
		}
	}
	s.AvgTime = totalDur / time.Duration(s.Total)
	return s
}

var _ = fmt.Println
